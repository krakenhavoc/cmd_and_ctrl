package game

import (
	"fmt"
	"log/slog"

	"github.com/google/uuid"
)

// triggers.go is the S19 auto-fire dispatcher: a single per-game
// listener that watches the event log and queues triggered abilities
// onto PendingTriggers without players having to click "trigger" by
// hand. Replaces the manual AnnounceTrigger path from S13.1 for any
// catalog card that declares a TriggeredAbility — manual announce
// stays for non-catalog and "hidden info" cases (cards in hand with
// cast-replacement triggers).
//
// Architecture:
//
//   - One process-lifetime triggerHarvester{} listener registered at
//     NewGame, sitting alongside layerVersionBump from S16. The
//     harvester carries no state — it walks per-event.
//   - Each card declares its triggers in effects.Spec.Triggered.
//     Cards/effects/wire.go bridges the slice into the game package
//     via the CatalogTriggers hook (effect_hooks.go).
//   - On every Event the harvester walks the battlefield, looks up
//     each card's TriggeredAbilities, and for matching event kinds
//     calls Predicate then Build. A non-nil StackItem from Build is
//     appended to g.PendingTriggers — same queue AnnounceTrigger
//     uses, drained APNAP-style by the existing S13.1 pipeline.
//   - LTB-style triggers (dies-triggers) need pre-move
//     characteristics (CR 603.10 last-known-information). Game keeps
//     a per-game snapshot map updated by the few LTB-emitting sites
//     in effect_api.go — see snapshotLKILocked + lastKnownBattlefield.
//
// Sub-PR 1 ships the dispatcher framework with zero card migrations.
// Sub-PRs 3-7 fill in the per-card Triggered declarations.
//
// Stack timing: a harvested item goes PendingTriggers → StackMeta
// (APNAP drain at the next priority boundary) → resolveTopAbilityLocked
// when every player passes in succession, which runs the item's
// Effect callback. Sub-PRs 3-5 originally applied effects inline
// from Build and returned nil (no stack item, no response window);
// that shortcut was retired — Build now returns a real item via
// NewTriggeredItem and the effect waits for resolution.

// NewTriggeredItem builds the StackItem for a triggered ability
// whose source is `source`: Kind StackItemTriggered, controller and
// owner = source.Controller, and Label for the stack overlay.
// Targets / Modes / X are left empty — a targeted trigger sets
// item.Targets on the returned value before handing it back from
// Build so the CR 608.2b re-check applies at resolve time.
//
// It takes NO effect (ADR 0041 P9, #1497, tier 4-final): what the
// item does is always data. A catalog row declares its Effect and
// the engine installs it and names the row on the item
// (buildTriggerItemLocked); an engine trigger with no row names a
// registered body (NewKeyedTriggeredItem). A catalog Build that calls
// this is a fill-in: it sets a label, a controller or Params and
// leaves item.Effect nil.
//
// The ID is left Nil; queueHarvestedTriggerLocked mints one.
func NewTriggeredItem(source *Card, label string) *StackItem {
	return &StackItem{
		Kind:         StackItemTriggered,
		Controller:   source.Controller,
		Owner:        source.Controller,
		SourceCardID: source.InstanceID,
		Label:        label,
	}
}

// NewKeyedTriggeredItem is NewTriggeredItem for an ENGINE trigger with
// no catalog row (ADR 0041 P9, #1497, tier 4): prowess, suspend,
// madness, the monarch, evoke's sacrifice, face-down ward. Effect is
// derived from the registered body rather than captured directly, and
// Body/Params are stamped alongside it, so a table with one of these on
// the stack is still a restore point — the same shape
// dt.stackItem() stamps for a fired delayed trigger.
func NewKeyedTriggeredItem(source *Card, label string, body BodyRef, params EffectParams) *StackItem {
	item := NewTriggeredItem(source, label)
	item.Effect = bodyEffect(body.key, params)
	item.Body, item.Params = body.key, params
	return item
}

// EntryWatch declares what a row that watches permanents entering the
// battlefield sees, so the trigger-order check can read its filter
// without calling AppliesTo (#3556).
type EntryWatch struct {
	// Land: only a land entering ("whenever a land ... enters").
	Land bool
	// YourControl: only a permanent entering under the row's
	// controller's control ("a land you control").
	YourControl bool
	// Subtypes: only a permanent with at least one of these subtypes
	// entering ("whenever a Dragon you control enters", Sword of the
	// Squeak's "a Hamster, Mouse, Rat, or Squirrel you control", #8203).
	// Empty: no subtype filter.
	Subtypes []string
	// Creature: only a creature entering ("whenever a creature enters",
	// "whenever another creature you control enters", #8340): Soul
	// Warden, Impact Tremors, Prosperous Innkeeper's life row.
	Creature bool
	// Nontoken: only a nontoken permanent entering ("whenever a nontoken
	// creature you control enters", Guardian Project, #8494). A token is
	// a token wherever it is (CR 111.1), and no effect makes it a card.
	Nontoken bool
	// MinPower: only a creature whose power is at least this as it
	// enters ("whenever a creature with power 4 or greater you control
	// enters", Garruk's Uprising, #8494). Zero: no power filter. Read
	// only beside Creature: a token's printed power counts only when no
	// static or entry replacement on the board could change it.
	MinPower int
	// Tapped: only a permanent that enters tapped (Amulet of Vigor's
	// "whenever a permanent you control enters tapped", #8538). A token
	// the batch is known to create untapped is not seen, unless a
	// replacement on the board could make it enter tapped.
	Tapped bool
	// Keyword: only a permanent with this keyword as it enters (Wingmantle
	// Chaplain's "whenever another creature you control with defender
	// enters", #8990), a canonical lowercase token. Empty: no keyword
	// filter. A token's template keywords are read only while no static on
	// the board could give it the keyword (keywordStaticInPlayLocked); a
	// card entering might have any keyword.
	Keyword string
	// Artifact: only an artifact entering ("whenever another artifact
	// you control enters", #8531): Simulacrum Synthesizer.
	Artifact bool
	// MinManaValue: only a permanent whose mana value is at least this
	// as it enters ("an artifact you control with mana value 3 or
	// greater", Simulacrum Synthesizer, #8531). Zero: no mana-value
	// filter. A token's mana value is its template's mana cost's, zero
	// for one with none (CR 202.3a), unless a copy effect could give it
	// another (CR 707.2).
	MinManaValue int
	// Enchantment: only an enchantment entering ("whenever an enchantment
	// you control enters", constellation, #9961): Setessan Champion,
	// Archon of Sun's Grace, Nessian Wanderer.
	Enchantment bool
	// Untapped: only a permanent that enters untapped (Charismatic
	// Conqueror's "whenever an artifact or creature an opponent controls
	// enters untapped", #10018). A token the batch is known to create
	// tapped is not seen, unless a replacement on the board that declares
	// no modification, and isn't entry-only, could change how it enters.
	Untapped bool
	// Opponent: only a permanent entering under an opponent of the row's
	// controller (CR 102.3; the Conqueror's "an opponent controls").
	Opponent bool
	// FaceDown: only a permanent that enters face down ("whenever a
	// face-down creature you control enters", Trail of Mystery and Kadena,
	// Slinking Sorcerer). A token a batch creates enters face up: no token
	// step creates one face down, and only a manifest, a cloak or a
	// "return it face down" step puts a face-down permanent, the 2/2 of CR
	// 708.2a, onto the battlefield.
	FaceDown bool
}

// Declared reports whether the row declares any entry filter.
func (w EntryWatch) Declared() bool {
	return w.Land || w.YourControl || len(w.Subtypes) > 0 || w.Creature || w.Nontoken || w.MinPower > 0 || w.Tapped || w.Keyword != "" || w.Artifact || w.MinManaValue > 0 || w.Enchantment ||
		w.Untapped || w.Opponent || w.FaceDown
}

// LifeWatch declares what a row that watches life totals changing sees,
// so the trigger-order check can read its filter without calling
// AppliesTo (#7820).
type LifeWatch struct {
	// YouGain: only the row's controller gaining life ("whenever you
	// gain life"), whatever else the row asks (the first time each turn,
	// during your turn).
	YouGain bool
	// OpponentFirstLossOnTheirTurn: only an opponent of the row's
	// controller losing life during their own turn, and only the first
	// time that turn ("whenever an opponent loses life for the first time
	// during each of their turns", Valgavoth, Harrower of Souls, #8580).
	// Such a row triggers at most once a turn, on the active player's
	// first loss.
	OpponentFirstLossOnTheirTurn bool
}

// GraveyardWatch declares what a row that watches cards changing zones
// sees, so the trigger-order check can read its filter without calling
// AppliesTo (#8156).
type GraveyardWatch struct {
	// NotFromBattlefield: only a card put into a graveyard from anywhere
	// other than the battlefield ("whenever a Lhurgoyf permanent card is
	// put into your graveyard from anywhere other than the battlefield",
	// Disa the Restless), whatever else the row asks.
	NotFromBattlefield bool
	// GraveyardMovesOnly: the zone moves the row sees are only cards put
	// into a graveyard or leaving one (Syr Konrad's "a creature card is put
	// into a graveyard from anywhere other than the battlefield, or a
	// creature card leaves your graveyard", Turntimber Sower's "land cards
	// are put into your graveyard from anywhere"), never a permanent or a
	// token entering the battlefield from elsewhere, or an exile from
	// anywhere but a graveyard (#8403). Its other watched kinds (a death,
	// a mill, a discard, a cast) are read as before.
	GraveyardMovesOnly bool
}

// DrawWatch declares what a row that watches cards being drawn sees, so
// the trigger-order check can read its filter without calling AppliesTo
// (trig161).
type DrawWatch struct {
	// YouDraw: only a card its controller draws ("whenever you draw your
	// second card each turn", On the Trail; "whenever you draw a card",
	// Niv-Mizzet), whatever else the row asks. Another player's draw
	// never triggers it.
	YouDraw bool
}

// LeaveWatch declares what a row that watches permanents leaving the
// battlefield sees, so the trigger-order check can read its filter
// without calling AppliesTo (#8617).
type LeaveWatch struct {
	// Creature: only a permanent that was a creature as it last existed
	// on the battlefield (CR 603.10a), whatever else the row asks:
	// Athreos, Shroud-Veiled's "whenever a creature with a coin counter
	// on it dies or is put into exile".
	Creature bool
	// OpponentsOnly: only a permanent an opponent of the row's controller
	// controlled as it last existed on the battlefield (Overseer of the
	// Damned's "whenever a nontoken creature an opponent controls dies",
	// #10216). A batch whose every leaver is known to be the row
	// controller's, or a teammate's, never triggers it.
	OpponentsOnly bool
	// Subtype: only a permanent that had this creature type as it last
	// existed on the battlefield (Plague Belcher's "whenever another Zombie
	// you control dies", #10216), the printed word before a text change.
	// A batch whose every leaver is known not to have it never triggers it.
	Subtype string
	// DiesOnly: only a permanent put into a graveyard from the battlefield
	// (CR 700.4: Meren of Clan Nel Toth's "whenever another creature you
	// control dies", #10346). A batch whose every leave is an exile never
	// triggers it: the exile steps (FootprintExileTargets, a delayed
	// "exile it" body) send the permanent to exile, and a replacement can
	// only send it on to another zone that isn't a graveyard (the command
	// zone, CR 903.9a) or exile it anyway.
	// TestLeaveWatchRowsMatchOnlyTheirFilter holds every declaration to it.
	DiesOnly bool
	// YourControlOnly: only a permanent the row's controller controlled as
	// it last existed on the battlefield (Bastion of Remembrance's
	// "whenever a creature you control dies", #10346). A batch whose every
	// leaver is known to be another player's never triggers it, and the
	// row's items for the ones it sees are read as items of the batch
	// (inducedDeathItemsLocked). TestLeaveWatchRowsMatchOnlyTheirFilter
	// holds every declaration to it.
	YourControlOnly bool
}

// ZoneMoveWatch declares what a row that watches zone moves sees, so the
// trigger-order check can read its filter without calling AppliesTo
// (trig154).
type ZoneMoveWatch struct {
	// LandPlaysOnly: the only zone moves the row sees are lands being
	// played (Horn of Greed's "whenever a player plays a land", Burgeoning's
	// "whenever an opponent plays a land"), the entries the engine stamps
	// Event.Played on (CR 305.4's distinction, #1326), whatever else the
	// row asks. A land put onto the battlefield, a card exiled or a token
	// created is never one.
	LandPlaysOnly bool
}

// DamageWatch declares what a row that watches damage being dealt sees,
// so the trigger-order check can read its filter without calling
// AppliesTo (#8177).
type DamageWatch struct {
	// CombatOnly: only combat damage ("whenever ~ deals combat damage to
	// a player", "whenever one or more creatures you control deal combat
	// damage to a player"), whatever else the row asks. Combat damage is
	// dealt only in a combat damage step (CR 510.2), never by a spell or
	// ability resolving.
	CombatOnly bool
	// DealtToSelfOnly: only damage dealt to the row's own object
	// ("whenever this creature is dealt damage": Brash Taunter, #9896),
	// whatever else the row asks. A batch whose items deal damage only to
	// players deals it none. TestDealtToSelfDamageRowsMatchOnlyTheirObject
	// probes every catalog row that declares it.
	DealtToSelfOnly bool
	// BySelf: only damage the row's own object deals ("whenever this
	// creature deals damage", Exalted Angel), whatever else the row asks
	// (trig151). The check sets such a row aside for a batch whose items
	// have only other objects deal damage.
	BySelf bool
	// AtLeast: only damage of at least this much in one event ("whenever a
	// source you control deals 5 or more damage to a player": Dragonborn
	// Champion, #10346), whatever else the row asks. The check sets such a
	// row aside for a batch whose every damage step deals a fixed amount
	// below it, while no replacement or multiplier on the board can raise
	// damage (damageAmountSetAsideLocked). Zero: no amount filter.
	// TestDamageAtLeastRowsMatchOnlyTheirAmount holds every declaration
	// to it.
	AtLeast int
}

// CounterWatch declares what a row that watches counters sees, so the
// trigger-order check can read its filter without calling AppliesTo
// (#8477).
type CounterWatch struct {
	// OnSelf: only a counter put on or removed from the row's own object
	// ("whenever a time counter is removed from this card", suspend's
	// "when the last time counter is removed from it"), whatever else the
	// row asks.
	OnSelf bool
	// LastRemoved narrows OnSelf to the last counter of this kind being
	// removed from the row's own object: vanishing's "when the last
	// [time counter] is removed from it, sacrifice it" (CR 702.63a,
	// #10216). The trigger-order check then sets the row aside for a
	// batch whose only touch of the object's counters is vanishing's
	// upkeep removal, one time counter each, when more are on it than the
	// batch removes (lastCounterRemovedSetAside). Leaving it unset is
	// always safe and costs a prompt.
	// TestLastRemovedCounterRowsSeeOnlyTheLastOne (cards/effects) holds
	// every declaration to it.
	LastRemoved string
}

// TriggeredAbility declares one auto-fire trigger on a catalog card.
// Cards declare a list (effects.Spec.Triggered) — typical creatures
// have zero entries, ETB-trigger creatures have one or two.
//
// The shape mirrors StaticAbility / ReplacementEffect: a Watches
// pre-filter for cheap event-kind dispatch, an AppliesTo predicate
// evaluated per event when the kind matches, and a Build callback
// that constructs the StackItem to enqueue.
type TriggeredAbility struct {
	// Watches is the set of event kinds this ability cares about. The
	// harvester skips the AppliesTo / Build pair when the live event's
	// Kind isn't in this list — a cheap pre-filter that keeps the
	// per-event walk linear in matching cards rather than total cards.
	// Empty / nil means "never fires" — declaring a trigger with no
	// Watches is a programming error and the harvester skips it —
	// unless State is set, which makes the row a state trigger that
	// watches no event at all.
	Watches []EventKind

	// EntryWatch is the filter of a row that watches permanents entering
	// the battlefield, declared as data beside its AppliesTo (ADR 0018's
	// amendment of 2026-12-11, #3556). The zero value declares nothing.
	// effects.Landfall sets it. It is a promise the trigger-order check
	// relies on (reactorLocked): AppliesTo matches no entry the filter
	// excludes, which TestEntryWatchRowsMatchOnlyTheirFilter probes for
	// every catalog row that declares one.
	EntryWatch EntryWatch

	// LifeWatch is the filter of a row that watches life totals changing,
	// declared as data beside its AppliesTo (ADR 0018's amendment of
	// 2026-12-24, #7820). The zero value declares nothing.
	// effects.WhenYouGainLifeOnly sets it. It is a promise the
	// trigger-order check relies on (reactorLocked): AppliesTo matches no
	// EventChangeLife the filter excludes, which
	// TestLifeWatchRowsMatchOnlyTheirFilter probes for every catalog row
	// that declares one.
	LifeWatch LifeWatch

	// GraveyardWatch is the filter of a row that watches cards changing
	// zones, declared as data beside its AppliesTo (ADR 0018's amendment
	// of 2026-12-25, #8156). The zero value declares nothing. It is a
	// promise the trigger-order check relies on (reactorLocked):
	// AppliesTo matches no move the filter excludes, which
	// TestGraveyardWatchRowsMatchOnlyTheirFilter probes for every catalog
	// row that declares one.
	GraveyardWatch GraveyardWatch

	// LeaveWatch is the filter of a row that watches permanents leaving
	// the battlefield, declared as data beside its AppliesTo (#8617). The
	// zero value declares nothing. It is a promise the trigger-order check
	// relies on (reactorLocked): AppliesTo matches no exit the filter
	// excludes, which TestLeaveWatchRowsMatchOnlyTheirFilter probes for
	// every catalog row that declares one.
	LeaveWatch LeaveWatch

	// ZoneMoveWatch is the filter of a row that watches zone moves,
	// declared as data beside its AppliesTo (trig154). The zero value
	// declares nothing. effects.LandPlaysOnly sets it. It is a promise the
	// trigger-order check relies on (reactorLocked): AppliesTo matches no
	// zone move that isn't a land being played, which
	// TestLandPlaysOnlyRowsMatchOnlyLandPlays probes for every catalog row
	// that declares one.
	ZoneMoveWatch ZoneMoveWatch

	// DrawWatch is the filter of a row that watches cards being drawn,
	// declared as data beside its AppliesTo (trig161). The zero value
	// declares nothing. effects.WhenYouDrawOnly sets it. It is a promise
	// the trigger-order check relies on (inducedDrawItemsLocked,
	// reactorLocked): AppliesTo matches no EventDrawCard of another
	// player, which TestDrawWatchRowsMatchOnlyTheirControllersDraws
	// probes for every catalog row that declares one.
	DrawWatch DrawWatch

	// DamageWatch is the filter of a row that watches damage being dealt,
	// declared as data beside its AppliesTo (ADR 0018's amendment of
	// 2026-12-25, #8177). The zero value declares nothing.
	// effects.CombatDamageOnly sets it. It is a promise the trigger-order
	// check relies on (reactorLocked): AppliesTo matches no noncombat
	// EventDealDamage, which TestDamageWatchRowsMatchOnlyCombatDamage
	// probes for every catalog row that declares one.
	DamageWatch DamageWatch

	// CounterWatch is the filter of a row that watches counters, declared
	// as data beside its AppliesTo (ADR 0018's sixtieth amendment,
	// #8477). The zero value declares nothing. Suspend's last-counter row,
	// an exile countdown's and effects.WheneverACounterIsRemovedFromThis
	// set it. It is a promise the trigger-order check relies on
	// (reactorLocked): AppliesTo matches no counter event on another
	// object, which TestCounterWatchRowsMatchOnlyTheirOwnObject probes
	// for every catalog row that declares one.
	CounterWatch CounterWatch

	// ManaTax declares, as data beside Effect, that the row is a fixed
	// mana tax ("unless that player pays {2}") and what a decline does
	// (ADR 0018's amendment of 2026-12-24, #7755). The zero value
	// declares nothing. The effect itself is unchanged and never reads
	// it; the trigger-order check does (taxBatchWhyLocked).
	ManaTax ManaTax

	// TapSelfDamage declares, as data beside AppliesTo, that this row is
	// "Whenever this permanent becomes tapped, it deals N damage to you"
	// (City of Brass, #6994). The trigger itself is unchanged: it still
	// watches EventTapCard and fires on every tap. The auto-tapper reads
	// the number only to rank a source whose tap costs life with the
	// painlands (tapSource.Pain), so it is not spent ahead of a source
	// that pays the same mana for nothing. Zero on every other row.
	TapSelfDamage int

	// TapToll declares, as data beside AppliesTo, that this row watches
	// another player's or its own controller's permanent being tapped for
	// mana and charges whoever tapped it: damage (Manabarbs, Tember City),
	// or the permanent itself (Price of Glory destroys it, Storm Cauldron
	// returns it, an opponent's Vorinclex keeps it tapped). The trigger is
	// unchanged and still fires by its own AppliesTo; only the auto-tapper
	// reads the toll, to rank such a source with the painlands or behind
	// an untap it would miss (tap55, #8386, #8387). The zero value
	// declares nothing.
	TapToll TapToll

	// CountersEventSpell declares, as data beside the Effect, that this
	// row's effect counters the spell whose cast triggered it ("Whenever
	// a player casts …, counter that spell": Chalice of the Void,
	// #7855). The trigger is unchanged; the stack view names that spell
	// (CounteredSpellForEffect) so a player, or the bot, can see that the
	// spell below will not resolve. Set it only on a row that watches
	// EventCast and counters item.Trigger.Event.CardID. False on every
	// other row.
	CountersEventSpell bool

	// CountersEventItem declares, as data beside the Effect, that this
	// row's effect counters the spell or ability that made a permanent
	// a target, unless its controller pays (ward, CR 702.21a; Amulet of
	// Safekeeping, Diffusion Sliver). The trigger has no target: the
	// item it counters is item.Trigger.Event.StackItemID. The trigger is
	// unchanged; smart auto-pass reads it (CounteredItemForEffect,
	// #8254) so a "can't be countered" grant answers it. Set it only on
	// a row that watches EventBecomesTarget and counters that item.
	// False on every other row.
	CountersEventItem bool

	// HostEffect marks a host's "When this creature enters, [effect]"
	// row (S7-09, augment.go): the ability an augment card completes
	// when it is combined with the host. The combined creature has the
	// augment's trigger condition with this row's effect instead of the
	// row itself, so a composite key carrying an augment part drops it
	// (mergedCatalogDef). False on every other row.
	HostEffect bool

	// State makes this row a CR 603.8 STATE TRIGGER: "When you control
	// no Islands, sacrifice this creature", "When there are five or
	// more plot counters on this enchantment, …". It is a condition
	// over the board, the source permanent and its controller, and the
	// ability triggers as soon as the game state matches it — not when
	// an event happens (CR 603.2's "or game state").
	//
	// The engine asks it after every event it emits and in each pass
	// of the CR 704.3 loop (ADR 0107 §1, owner decision 1), so a state
	// that holds only for a moment inside a resolution still triggers,
	// as CR 603.8's own example says. It asks only battlefield
	// permanents, through TriggersForCard, so a permanent that has lost
	// its abilities (CR 613.1f) has no state triggers.
	//
	// The CR 603.8 latch — "doesn't trigger again until the ability has
	// resolved, has been countered, or has otherwise left the stack" —
	// is derived, never stored: the ability is latched while the stack,
	// the trigger queue, the resolving slot or an open announcement
	// prompt holds an item of this row from this OBJECT (CR 400.7). See
	// state_triggers.go.
	//
	// A state trigger watches nothing (Register refuses Watches beside
	// State) and must declare its Effect, so its stack item is keyed
	// (ADR 0041 P9) and a table with one waiting is a restore point.
	//
	// The field is a KEY, not the condition: the condition is a
	// StateCondition registered under it (RegisterStateCondition), in a
	// package-level registry no Game reaches. So the declaration a
	// trigger's resume frame carries holds no new func, and the ADR 0041
	// closure ratchet gains no route (AGENTS.md §5). The key lives only
	// on catalog rows, which the running binary rebuilds on restore; it
	// is never written to a snapshot, because a queued or stacked state
	// trigger names its ROW (AbilityRef), not its condition. Empty means
	// "not a state trigger".
	State string

	// StateWatch declares what a state trigger's condition reads, for the
	// trigger-order check (trigger_independence.go, ADR 0018's
	// fifty-seventh amendment, #8153): nil for a condition it can't read,
	// which keeps every batch on the board asking. Only the registry's
	// constructors set it, beside the condition they file, so it says
	// what that condition reads and no more. Plain data: never on a
	// snapshot, no func.
	StateWatch *StateWatch

	// AppliesTo decides whether this specific event triggers this
	// specific source card. Receives a live pointer to the source on
	// the battlefield (or wherever the harvester found it) and the
	// last-known-information snapshot for LTB-style cases. For an ETB
	// trigger the AppliesTo typically reads ev.CardID == source.InstanceID;
	// for a "whenever an opponent draws" trigger it checks ev.Actor !=
	// source.Controller. Returning false silently skips the trigger.
	//
	// Runs under g.mu held in write mode (the harvester runs from
	// notifyListenersLocked). MUST NOT call public locking mutators.
	AppliesTo func(ev Event, source *Card, sourceLKI Characteristic, g *Game) bool

	// EventTargetIsGrantActivator narrows a row of a GRANTED bundle to an
	// event whose Target is the player the granting effect named as "you"
	// (GrantedAbility.Activator), per grant: "When this permanent deals
	// damage to the player who cast Hellish Rebuke" (S82 AFR). A row that
	// is not a granted one never passes it. Judged beside AppliesTo, in the
	// battlefield harvest, against the grant this very row came from, so
	// two Rebukes from two casters each give their own caster's trigger.
	EventTargetIsGrantActivator bool

	// Build constructs the StackItem to append to PendingTriggers.
	// The item carries the trigger's announce-time choices (targets
	// picked now, per CR 603.3d) and an Effect callback that runs
	// when the item resolves off the stack — see NewTriggeredItem
	// for the one-liner most cards want. Build itself must NOT
	// mutate game state: the ability hasn't resolved yet, and
	// applying the effect here would deny every player their
	// response window (Stifle, counter-the-trigger, sacrifice in
	// response). Returning nil suppresses the trigger — e.g. a
	// targeted trigger with no legal target (CR 603.3d: it's removed
	// from the stack / never put there).
	//
	// Runs under g.mu held in write mode. MUST NOT call public
	// locking mutators.
	//
	// ADR 0041 P9 (#1497, tier 4-2): a declaration that sets Effect
	// below needs no Build at all — the engine builds the item. A Build
	// kept beside an Effect only FILLS IN data the engine cannot know
	// (a controller override, a computed label, Params) and must leave
	// item.Effect nil; the engine then installs Effect itself. A Build
	// that sets item.Effect while Effect is declared is an
	// effectKeyFault. A Build with no Effect beside it is the legacy
	// shape the tail of tier 4 retires (testdata/legacy_trigger_builds.txt).
	Build func(ev Event, source *Card, sourceLKI Characteristic, g *Game) *StackItem

	// Effect is what the ability does when its item resolves, declared
	// on the row itself (ADR 0041 P9, #1497, tier 4-2). When it is set
	// the engine builds the item — NewTriggeredItem(source, Key) with
	// Effect installed, or Build's item with Effect installed — and, for a row
	// the catalog registered, stamps it with the row's name
	// (Body "catalog/triggered" plus Params.Ability), so a table with
	// the trigger waiting on the stack is still a restore point:
	// restore looks the row up again and takes its Effect, its target
	// clause and its mode clause from the running binary.
	//
	// The contract StackItem.Effect has always had, and now it is load
	// bearing: read everything off the item (its Trigger, Targets,
	// Params, Payload) and the game handed in, and capture nothing
	// that was only true when the ability triggered. A value that was
	// is either on item.Trigger already (#1223) or goes into Params
	// from a fill-in Build.
	Effect func(g *Game, item *StackItem) error

	// TargetsFromReadsBoard declares that TargetsFrom reads more than
	// its trigger context and the source's identity — the board, or the
	// source's CURRENT controller (ADR 0041 P9's TargetsFrom audit,
	// tier 4-2). Restore re-derives a stamped trigger's clause by
	// calling TargetsFrom again on the RESTORED board, which is exact
	// only for a clause that reads nothing the board can change, so a
	// row that sets this is never stamped: its item stays a census
	// closure, and the row is on the legacy list. The seat list is not
	// the board (a seat is permanent once the game starts), and the
	// controller as the ability triggered is on the trigger context
	// (tc.Object), which is how Molten Primordial's one clause per
	// opponent stopped needing the flag. No catalog row sets it today.
	TargetsFromReadsBoard bool

	// StampColorsAmongYours has the dispatch count the colors among the
	// permanents the source's controller controls ONCE, as the trigger
	// triggers, and carry the count on the trigger context
	// (TriggerContext.ColorsAmongYours). It is data, not a func: a TargetsFrom
	// that wants "up to X targets, X the number of colors among permanents
	// you control" (Prismabasher's Vivid) reads the count off its context
	// like Aurelia's Vindicator reads the event's Amount, so it reads nothing
	// the board can change and needs no TargetsFromReadsBoard — restore
	// re-derives the same clause from the carried count.
	StampColorsAmongYours bool

	// SourceBlind records that this row's Effect reads nothing of its
	// stack item but the controller: not its source object, not its
	// trigger context, not its targets, modes or Params. Two items of
	// such a row with the same controller are then one effect queued
	// twice, so the CR 603.3b order between them cannot change the game
	// and seatNeedsTriggerOrder skips the prompt for a batch of them
	// (#1968, ADR 0018's #1968 amendment).
	//
	// ENGINE-OWNED, like StackItem.Commutes. A card file never sets it:
	// the catalog registry computes it as it files each definition
	// (effects.fileDef) and overwrites whatever the row carried. It is
	// true only for a row with no Build, no target or mode clause, whose
	// Effect is an effects.Do of primitives on the registry's
	// source-blind list. Anything else — a hand-written closure, a
	// primitive that reads or acts through its source — is false and
	// keeps asking.
	SourceBlind bool

	// Footprint is what this row's Effect does, step by step, in the
	// declared vocabulary the trigger-order independence check reads
	// (#2884, trigger_independence.go, ADR 0018's #2884 amendment). Nil
	// means the engine cannot describe the effect, and a batch with such
	// an item keeps its CR 603.3b prompt.
	//
	// ENGINE-OWNED, like SourceBlind: the catalog registry derives it as
	// it files each definition (effects.classifyFootprint), from a row
	// with no "you may" and no mode clause whose Effect is an
	// effects.Do of primitives that each declare a step. A row with a
	// Build gets one too; the check accepts an item it built only when
	// that item carries nothing the footprint does not read. A card file
	// never sets it, and the registry overwrites whatever a row carried.
	Footprint []FootprintStep

	// ManaTaxDecline is what a declined ManaTax does beyond its draws and
	// its counter, as footprint steps: the Treasure a declined Smothering
	// Tithe makes (ManaTax.Treasures, #8736). Like Footprint, the registry
	// sets it from the declaration and a card file never does.
	ManaTaxDecline []FootprintStep

	// row is the catalog identity the registry stamped on this row
	// (IdentifyCatalogRows): the key whose Triggered list holds it and
	// its index there. Zero for a row the catalog did not register — an
	// engine trigger, a test stub, a reflexive trigger — which is never
	// stamped. See ability_ref.go.
	row catalogRowID

	// reflexive is the plain data a CR 603.12 reflexive trigger was
	// created from (#4407, reflexiveTriggeredAbility): its label, body
	// key, params, payload, "you may", source object and turn-over
	// count. It is the second way a paused frame names its ability,
	// beside row: a reflexive trigger has no catalog row, so its frame is
	// written by body key and rebuilt by the constructor that made it.
	// Nil for every other row, and for a reflexive trigger whose "you
	// may" names a Chooser func (no caller does), which stays counted.
	reflexive *reflexiveFrameSnapshot

	// OptionalPrompt is the CR 603.5 "you may" of an optional
	// trigger. The ability goes on the stack like any other (its modes
	// and targets chosen then, CR 603.3c/d) and the item carries the
	// question (StackItem.Optional); as it resolves, a
	// PendingChoiceTriggerPrompt asks the source's controller (or the
	// override chooser). "Yes" runs the effect; "No" resolves the item
	// doing nothing (#2494, optional_trigger.go). BeforeStack keeps
	// the one exception, miracle's reveal, asked as the card is drawn.
	//
	// Nil means mandatory. Added in S19 sub-PR 2.
	OptionalPrompt *TriggerOptionalPrompt

	// Modes is the CR 700.2 mode clause of a modal triggered ability
	// ("choose one — put a +1/+1 counter on this creature; create a
	// Treasure token; you gain 2 life"). The same game.ModeSpec a
	// modal spell and a modal activated ability declare — one struct,
	// three owners (#764, ADR 0065 §3).
	//
	// The choice is made as the ability is put on the stack (CR
	// 603.3c): before the CR 603.3d target pick, through a mode_pick prompt to the source's
	// controller. An option whose target clause has no legal target
	// is not offered, and if that leaves fewer than Min the trigger
	// is removed without any prompt at all.
	//
	// The chosen occurrences land on the built item's Modes and each
	// bullet's ModeOption.Effect runs at resolution in announce
	// order; a card that would rather branch by hand reads
	// effects.Context.HasMode in the Build closure's effect instead.
	// Added by #764.
	Modes *ModeSpec

	// Targets is the S20 structured target clause for a targeted
	// trigger ("destroy target artifact or enchantment"). When set,
	// the harvester computes the legal set at trigger time (CR
	// 603.3d — targets are chosen as the ability is put on the
	// stack): an empty set drops the trigger without any prompt; a
	// non-empty one queues a pick_target prompt for the controller
	// (an optional trigger's too: its "you may" waits for resolution,
	// CR 603.5). The chosen
	// TargetRef is stamped onto the built item's Targets, the item
	// remembers the spec, and resolution re-checks it (CR 608.2b).
	// Build / Effect read item.Targets[0]. Added in S20 sub-PR 2.
	Targets *TargetSpec

	// TargetsFrom is `Targets` for a clause that is a fact about WHAT
	// HAPPENED: "return to your hand target artifact card in your
	// graveyard with lesser mana value" (Scrap Trawler), where
	// "lesser" is lesser than the mana value of the artifact that was
	// just put into a graveyard.
	//
	// Non-nil wins over `Targets`, which such a card leaves nil —
	// declaring both would be two answers to one question. Called
	// with the trigger's own CR 603.10 context (trigger_event.go) and
	// a value copy of the source, at every point the dispatch needs
	// the clause: the CR 603.3d "can this be filled at all" check,
	// the target walk, and the spec stamped onto the item for the
	// CR 608.2b re-check. Returning nil is "this trigger targets
	// nothing after all", which is a legal answer and drops the
	// clause rather than the trigger.
	//
	// A FUNCTION rather than a predicate that receives the context,
	// because the event changes the clause's COUNT and LABEL as
	// readily as its predicate — "up to X target creatures", where X
	// is the damage that was dealt — and a spec is the only thing
	// that can say all three.
	//
	// Runs under g.mu in write mode. MUST NOT call public locking
	// mutators, and must be a pure read of its arguments plus the
	// board: it is called more than once for one trigger (once per
	// prompt step) and every call must agree. Not persisted — catalog
	// data, like Targets. Added in #1223.
	TargetsFrom func(tc TriggerContext, source *Card, g *Game) *TargetSpec

	// HasLegalTarget reports whether the trigger has a legal
	// target / will actually do something at fire time. Optional —
	// nil means "assume the effect always has an effect" (e.g.
	// Mulldrifter's unconditional draw). When set, it is evaluated as
	// the optional trigger's "you may" is asked at resolution (#2494)
	// and the result stamped onto the PendingChoice (NoLegalTarget). The client uses
	// this to warn the chooser that answering "Yes" will pass without
	// effect — the S19 sandbox auto-targeter (pickFirstOpponent*)
	// only ever picks opponent-controlled permanents and there is no
	// target-selection UI until S20, so a "Yes" with no legal target
	// silently no-ops, which reads as a bug. Surfacing the warning
	// removes that confusion until the S20 picker lands.
	//
	// Runs under g.mu held in write mode. MUST NOT call public
	// locking mutators. Added in S19 follow-up.
	HasLegalTarget func(ev Event, source *Card, sourceLKI Characteristic, g *Game) bool

	// FromStack marks a trigger that fires while its source is a
	// SPELL ON THE STACK rather than a permanent on the battlefield
	// — "When you cast this spell, ..." (cascade, CR 702.85a; storm;
	// the ripple / replicate family). Nothing else in the catalog
	// triggers from there.
	//
	// The harvester scans the battlefield, because that is where
	// abilities live (CR 113.6). A trigger like cascade's is not on
	// a permanent: it is on an object that exists only between
	// announce and resolution, and by the time it would reach the
	// battlefield the event has long passed.
	//
	// An opt-in FLAG rather than a blanket stack scan, and the
	// distinction matters. A creature spell sitting on the stack
	// carries its permanent's declared triggers with it — "whenever
	// another creature enters, ..." — and a blanket scan would fire
	// those from the stack, a turn early and from a zone where the
	// ability does not exist. The flagged scan is narrow in both
	// directions: only EventCast, and only the card that event names.
	//
	// Added in S28.
	FromStack bool

	// FromStackOnOtherCasts marks a trigger that fires while its source
	// is a spell on the stack, for EventCast of ANOTHER spell (S82 GAP9
	// seam S9-22, #6479): Summitfest Closing Ceremony's covercast,
	// "Whenever you cast another instant or sorcery spell, if five or
	// more mana was spent to cast it, this card intensifies." An instant's
	// triggered ability functions only while it is on the stack (CR
	// 113.6), so the harvest walks the other spells on the stack for
	// rows with this flag (harvestOtherCastsFromStackLocked); the spell
	// just cast never answers its own cast here. Plain catalog data.
	FromStackOnOtherCasts bool

	// Keyword is the machine-readable name of the KEYWORD ability this
	// trigger is — "cascade" (CR 702.85), "storm" (CR 702.40),
	// "prowess" (CR 702.108) — and empty for every hand-written
	// trigger, which is almost all of them (#1258).
	//
	// Stamped by the keyword's constructor (effects.Cascade,
	// effects.Storm) or by the engine's own keyword-trigger table
	// (prowess.go), never by a card file, so it cannot disagree with
	// what the ability does. It exists to be READ: the caveat drift
	// guard (cards/coverage) asks "does this card have cascade" by
	// walking the card's triggers for the name, the way it already
	// asks about flashback through an alternative cost's key.
	//
	// Catalog data, not persisted, and not a behaviour switch —
	// nothing in the harvest path branches on it.
	Keyword string

	// KeywordRow marks the row as part of a keyword ability for a lend
	// of that keyword (S82 GAP12, keyword_abilities.go): its CR 702 name
	// ("max speed", "champion"), where Keyword is not set. Unlike
	// Keyword it leaves the row on the art tile (AbilityRowsOf), for a
	// keyword that has no chip there. Catalog data; not persisted.
	KeywordRow string

	// BackupShares is what a backup ability (Keyword "backup", CR
	// 702.165a) shares with another creature it targets: "it also gains
	// the [non-backup abilities printed below this one] until end of
	// turn", as data, so a watcher can read it off the row (Huge Truck's
	// "gains all of the backup abilities shared this way", S82 seam S11-01,
	// backup_shares.go). Nil on every other row.
	BackupShares *BackupShare

	// Zones is WHERE this ability watches from (CR 113.6, #925). Nil
	// — the answer for all but a handful of cards — means the
	// battlefield, which is where abilities live. {ZoneGraveyard} is
	// "when you cycle this card" (CR 702.29c) and Bloodghast's
	// landfall; {ZoneExile} is suspend's upkeep countdown (CR
	// 702.62b).
	//
	// A declared zone list IS the list: an ability that names the
	// graveyard does not also fire from the battlefield. The same
	// default and the same rule as ActivatedAbilityShape.Zones (ADR
	// 0062 Decision 1) and CastableZones, read through TriggerZones /
	// TriggerWatchesFromZone in trigger_zones.go, which is also where
	// the per-zone index and the one extra harvest live.
	Zones []ZoneKind
	// LeavesGraveyard marks a graveyard trigger that takes its own card
	// out of the graveyard it was just put into: "when this is put into
	// a graveyard from anywhere, shuffle it into its owner's library"
	// (Worldspine Wurm, the Incarnations), "its owner shuffles their
	// graveyard into their library" (Kozilek, Emrakul, Ulamog), "exile
	// it" (Bone Rattler). CardGraveyardUses does not count it, and the
	// card says so on a search or look (CardLeavesGraveyard), so a bot
	// putting it into the graveyard on purpose knows it won't stay
	// (#7643's audit).
	LeavesGraveyard bool

	// Key names this ability for the OncePerBatch check: the stack
	// label it announces with. The effects constructors stamp it from
	// the label they are given; a hand-written ability may set it, or
	// leave it empty to mean "any trigger from this source". Not
	// persisted — it is catalog data.
	Key string

	// OncePerBatch is "whenever ONE OR MORE …": the engine emits one
	// event per creature that attacks, enters or deals damage, and a
	// printed once-per-batch ability must not fire once per event.
	// With this set the harvester fires the ability (matched by Key,
	// or by source when Key is empty) for the FIRST matching event of
	// an event batch and declines every later event of that SAME
	// batch — and fires again for the next batch, whatever is still
	// on the stack from the last one (CR 603.2c). Before #587 every
	// card that needed it scanned by hand, four slightly different
	// ways.
	//
	// A batch is every event emitted between two points where play
	// moves on: a stack item beginning to resolve, and the turn cursor
	// entering a new step. One resolution is one batch, one turn-based
	// action is one batch. #594 shipped this flag with an "is an item
	// of this ability in flight" check standing in for the batch;
	// #829 replaced that with the real batch identity on Event.Batch,
	// because an item on the stack outlives the batch that put it
	// there and was swallowing the next one. See event_batch.go.
	OncePerBatch bool

	// OnlyOnce is "This ability triggers only once." (Acrobatic
	// Cheerleader, #5245): once for the life of the OBJECT, not once
	// each turn. The harvester records the first time the ability
	// triggers, under (source object, Key), and every later match of
	// that object is declined, on any turn, however the first one went
	// (countered, fizzled or resolved). A trigger doubler adds no
	// instance either: the printed ruling is that an effect that would
	// make it trigger again does nothing. A new object after a zone
	// change (CR 400.7) may trigger again. Plain data; the record is
	// Game.OnlyOnceTriggered, carried by the snapshot. See
	// trigger_only_once.go.
	OnlyOnce bool

	// OnlyTimes widens OnlyOnce to "this ability triggers only N times"
	// (Alchemy's N-time boons, Mangled Soulrager's twelve-time boon, S82
	// GAP7 f094, #6479): with OnlyOnce set, the object may trigger it this
	// many times in all, the same record counting up. Zero and one mean
	// once. Plain data.
	OnlyTimes int

	// NotPutByThisAbility is the intervening "if it wasn't put onto the
	// battlefield with this ability" (#3933, CR 603.4: Kodama of the East
	// Tree). An EventETB whose entry this very ability made — the event's
	// CauseSource is this source object and its CauseAbility this row —
	// does not trigger it, so one Kodama cannot chain off itself. The
	// cause is fixed with the event, so the check as it resolves always
	// agrees with the one as it triggered. The row must be nameable
	// (a declared Effect); effects.Register holds that.
	NotPutByThisAbility bool

	// LeavesGraveyardLookBack marks a row "When this card leaves your
	// graveyard" (S82 GAP10, #6479: Oglor, Devoted Assistant's perpetual
	// grant). It is a leaves-a-graveyard ability that looks back in time
	// (CR 603.10a): the card has left, so no zone walk finds it where the
	// ability functions. The row declares the graveyard (Zones) so no walk
	// fires it from where the card went, and harvestLeftGraveyardSelfLocked
	// asks it of the card wherever it went. Read only on a card's perpetual
	// grants. Plain data.
	LeavesGraveyardLookBack bool

	// OwnArrival marks a graveyard row that triggers only on its own card
	// being put into the graveyard (#9054): "When this is put into a
	// graveyard from anywhere" (Bone Rattler, the Eldrazi titans) and
	// "from your library" (Narcomoeba). It has fired by the time the card
	// is there, so AbilityRow.InGraveyard leaves it out. Plain data, set
	// by the effects helpers that build those rows.
	OwnArrival bool

	// SubjectIsEventSource makes the trigger's subject
	// (TriggerContext.Object) the event's SOURCE rather than its
	// object: "whenever a creature you control deals combat damage to
	// a player, you gain life equal to that creature's toughness"
	// (Ikra Shidiqi), where the creature is Event.Source and the
	// damaged player has no object. The snapshot is the same CR 603.10
	// last-known information, taken at the same moment (#3033). Catalog
	// data, never persisted.
	SubjectIsEventSource bool

	// XFromCast stamps the built item's XValue with the X its source
	// was cast with (Card.CastX), the engine's own cast record: "when
	// this enters, create an X/X token" (Arboreal Alliance, CR
	// 107.3m). Only for a row with a declared Effect and no Build. The
	// independence check accepts that XValue as plain (#3033). Catalog
	// data, never persisted.
	XFromCast bool

	// XFromEventAmount sizes a CountFromX target clause by the
	// triggering event's Amount: "When you cycle this card, destroy up
	// to X target artifacts" (Rampaging War Mammoth, #6085), where X is
	// the cycling cost's X that EventCycle carries. See
	// trigger_event_x.go. Catalog data, never persisted.
	XFromEventAmount bool

	// PerCounter is "whenever a [kind] counter is put on ~": the
	// counter kind whose placement this ability triggers on ONCE PER
	// COUNTER (#1841, CR 603.2c and the Fathom Mage rulings). The
	// engine emits one EventCounterPlaced per placement, and a
	// replacement (Doubling Season, Hardened Scales) has already
	// settled the count by then, so the number of counters the event
	// put is the number of occurrences: two counters are two triggers,
	// each its own stack object and each its own "you may". A removal
	// or another kind is zero occurrences. Counters a permanent enters
	// with are placed after it arrives, so they count too (CR 122.6),
	// and a later placement is measured from them (#4865).
	// Empty — every other ability — is one occurrence per event. Plain
	// data, not a func. See counterPlacedDeltaLocked.
	PerCounter string

	// PerCounterRemoved is the removal twin of PerCounter (#2466):
	// "whenever a [kind] counter is removed from ~" triggers ONCE PER
	// COUNTER removed (CR 603.2c, Protean Hydra's ruling). The same
	// EventCounterPlaced carries a removal as a lower post-change
	// total, so the number of counters it took off is the number of
	// occurrences. Removal by any cause counts — a cost, an effect, the
	// CR 704.5q cancel, prevented damage — and a placement or another
	// kind is zero occurrences. Counters that go away because the
	// permanent LEFT the battlefield are not removed at all (CR 122.2,
	// the permanent no longer exists): the engine clears them with the
	// card and emits no event, so nothing fires. Plain data, not a
	// func. See counterRemovedDeltaLocked.
	PerCounterRemoved string

	// BatchKey is the SECOND dimension of the OncePerBatch key: the
	// distinct object the printed clause quantifies over, read off
	// the event (#784).
	//
	// CR 603.2c fires one trigger per occurrence, and a clause that
	// names an object counts one occurrence per object — "whenever
	// one or more creatures you control deal combat damage to A
	// PLAYER" is once per player dealt damage, not once per damage
	// step (Keeper of Fables, ruling 2019-10-04), and "whenever you
	// attack A PLAYER" is once per player attacked (Horizon
	// Explorer, Neyali). Key alone cannot say that: it is static
	// catalog data and the player is only known from the event.
	//
	// With this set the guard becomes "(source, key, this player)
	// once per batch": three creatures hitting three opponents in
	// one damage step are three triggers, and two creatures hitting
	// one opponent are one. Nil — the usual case — leaves the guard
	// keyed on (source, key) alone.
	//
	// Runs under g.mu in write mode, from the harvest path. MUST NOT
	// call public locking mutators. Not persisted; catalog data, like
	// Key. See effects.OncePerBatchPerPlayer for the one reading the
	// catalog uses.
	BatchKey func(ev Event, source *Card, g *Game) string

	// AtBatchEnd defers the ability until the event batch it triggered
	// in has finished (#2183, life_batch.go). The ability still
	// watches events and AppliesTo still runs per event, but only as a
	// loose pre-filter ("an opponent lost life"): a match is staged,
	// and when play moves on (the next priority grant, or the next
	// batch opening) the condition is asked ONCE with the batch's
	// final totals and the ability dispatches if it holds. That is
	// what "exactly 1 life" needs: the total is not known until every
	// simultaneous loss has landed.
	//
	// Plain data, not a func, so an ability carried in a prompt's
	// resume frame adds nothing to the closure census. Needs a
	// non-empty Key (the staged match is found again by it), and fires
	// from a permanent only. Dispatch then runs the same suppression,
	// OncePerBatch and doubling steps as any trigger, so set
	// OncePerBatch as well for a "one or more" clause. Not persisted;
	// catalog data.
	AtBatchEnd *BatchEndCondition

	// Chapter is the Saga chapter number this ability is printed
	// against — 1 for "I —", 3 for "III —" (CR 714.2b). Zero for
	// every ability that is not a chapter, which is every ability on
	// every card that is not a Saga.
	//
	// It is declarative data, not a second trigger condition: the
	// ability still watches EventSagaChapter and still predicates on
	// the chapter number, exactly as effects.ChapterTrigger writes
	// it. What this field adds is a way for the ENGINE to read the
	// card's FINAL chapter off the declarations, which is what the
	// CR 704.5s sacrifice needs and what nothing else on the card can
	// tell it. See game.SagaFinalChapter.
	//
	// Added in S27.
	Chapter int

	// ActiveWhen is the CR 716 / 719 / 721 / 709.5 designation gate:
	// this trigger exists only while its source permanent has the
	// designation named. A Case's "Solved — whenever …" is
	// CaseSolved(); a Class's level-3 trigger is ClassLevel(3). The
	// zero value is "no gate".
	//
	// Evaluated in TriggersForCard / TriggersForKey and nowhere else,
	// so a gated-off trigger is never matched, never prompted and
	// never queued. Distinct from Chapter, which is declarative data
	// about a Saga rather than a condition. See designations.go and
	// ADR 0071.
	ActiveWhen Designation

	// Purpose is what the row does, as printed amounts (ADR 0126 §6):
	// DeathPayoff on Blood Artist's "whenever a creature dies", a
	// Sweep on a saga chapter that destroys all creatures. Catalog data
	// projected onto the row's `ability_rows` entry; the engine never
	// reads it.
	Purpose Purpose

	// Exert marks a row as one of exert's (ADR 0130's amendment of
	// 2026-10-07): ExertRowLinked on the "when you do" trigger linked
	// to "You may exert this creature as it attacks" (CR 607.2h), and
	// ExertRowPayoff on "Whenever you exert a creature". Set by
	// effects.WhenExerted and effects.WheneverYouExert and nowhere
	// else; projected onto the row's `ability_rows` entry for the bot,
	// which prices an exert by these rows' purposes. The engine never
	// reads it.
	Exert ExertRow

	// Dies marks a row that triggers when its own object dies ("When
	// this creature dies, …": Doomed Traveler, Solemn Simulacrum). Set
	// by effects.WhenThisDies and effects.WhenThisEntersOrDies, and on
	// the few rows written by hand around effects.CardDied; projected
	// onto the row's `ability_rows` entry for the bot, which prices a
	// creature whose death pays something as costing less to lose
	// (#6611). The engine reads it in two places, both in the
	// trigger-order check: it allows such a row on a token template
	// (tokenTemplateInert, #8409), and it sets one aside on a permanent
	// the batch can't take off the battlefield (ownDeathSetAsideLocked,
	// #8572). TestOwnDeathRowsWatchOnlyTheirOwnObject holds every such
	// row to firing only on its own object's death.
	Dies bool

	// DamagedPayoff marks a row that pays its controller whenever its own
	// object is dealt damage, combat or not (Boros Reckoner, enrage). Not
	// set on a row that costs its controller (Jackal Pup), waits for
	// combat damage or a minimum, or watches other objects too. Projected
	// onto the row's `ability_rows` entry for the bot, which prices damage
	// that does not kill such a creature as a loss (#7099). The engine
	// never reads it.
	DamagedPayoff bool

	// Enters marks a row that triggers only as its own object enters
	// ("When this creature enters, …": Gray Merchant of Asphodel). Set by
	// effects.WhenThisEnters and effects.OffspringToken (#8539), and by the registry for a row that spells the
	// same trigger out (effects.IsWhenThisEntersRow, #8019); projected onto the row's
	// `ability_rows` entry for the bot, which does not price a permanent
	// on the battlefield for a trigger it has used (#7637). It is also a
	// promise the trigger-order check relies on (reactorLocked, #7813):
	// the row watches nothing but EventETB and matches no other object's
	// entry, which TestEntersRowsMatchOnlyTheirOwnEntry probes for every
	// catalog row that sets it.
	Enters bool

	// OwnEntryRow says how an Enters row may be read before its object has
	// entered, by the trigger-order check for a dies-return that brings the
	// row's card back (dies_return_entry_footprint.go, #8297). Empty means
	// it may not: its condition is narrower than its own entry, or it asks
	// for something the check can't read. ENGINE-OWNED, like SourceBlind:
	// the catalog registry sets it (effects.classifyOwnEntryRows) and
	// overwrites whatever a card file set.
	OwnEntryRow OwnEntryRowKind

	// OwnEntry marks a row that watches EventETB beside other kinds and
	// whose entry condition matches only its own object entering
	// ("whenever ~ enters or attacks": Sun Titan, Omo, Queen of Vesuva,
	// #8498). Set by effects.WhenThisEntersOrAttacks, WhenThisEntersOrDies
	// and WhenThisEntersOrLeaves. Unlike Enters, the row is not used up
	// once its object is on the battlefield, so the bot does not price it
	// as used; it reads it only for a self-mill its row declares, which a
	// cast sets off as it would an Enters row's (#8706: Blight Titan).
	// The trigger-order check sets it aside for a batch whose only
	// watched kind is a permanent entering (ownEntrySetAside), which
	// TestEntersRowsMatchOnlyTheirOwnEntry probes for every catalog row
	// that sets it.
	OwnEntry bool

	// NotHostTrigger marks an Equipment's row that watches only attacks or
	// only damage and yet does not trigger on its equipped creature
	// attacking or dealing combat damage to a player (Fiendlash, Giant's
	// Skewer, Ancestral Katana), so the row's HostTrigger is not read off
	// Watches (#7669, host_trigger.go). Set by effects.NotHostTrigger. The
	// engine never reads it.
	NotHostTrigger bool
	// EntersTreasures is how many untapped Treasures an Enters row makes
	// for its controller whenever it resolves, with no choice, target or
	// condition (Prosperous Innkeeper 1). A tapped Treasure is not
	// counted. ENGINE-OWNED, like SourceBlind: the catalog registry reads
	// it off the row's Effect (effects.classifyEntersTreasures) and
	// overwrites whatever a card file set. Projected onto the row's
	// `ability_rows` entry for the bot, whose turn plan may spend that
	// mana on its next cast (#7871). The engine never reads it.
	EntersTreasures int
	// DeathTreasures is how many untapped Treasures a death_payoff row
	// (Purpose.DeathPayoff) makes for its controller each time it
	// resolves, with no choice, target or condition (Pitiless Plunderer
	// 1, judged84). ENGINE-OWNED, read off the row's Effect as
	// EntersTreasures is (effects.classifyEntersTreasures). Projected
	// onto the row's `ability_rows` entry for the bot, which may spend
	// that mana after a death it causes. The engine never reads it.
	DeathTreasures int

	// TurnedUp marks a row that triggers only as its own object is turned
	// face up, or as it enters or is turned face up (Ainok Survivalist,
	// Ponyback Brigade). Set by effects.WhenThisIsTurnedFaceUp and
	// effects.WhenThisEntersOrIsTurnedFaceUp and nowhere else; read only
	// by AbilityRow.Spent (#7619). The engine never reads it.
	TurnedUp bool
}

// ExertRow is TriggeredAbility.Exert: which of exert's triggers a row
// is. The zero value is "not an exert row".
type ExertRow string

const (
	ExertRowLinked ExertRow = "linked"
	ExertRowPayoff ExertRow = "payoff"
)

// TriggerOptionalPrompt is the declarative payload for the "ask
// before firing" gate. Question is rendered in the client prompt
// dialog; Chooser optionally overrides the default chooser
// (source.Controller) for opponent-prompted triggers.
type TriggerOptionalPrompt struct {
	// Question is the dialog header text. Empty falls back to the
	// source card's name on the client.
	Question string

	// Chooser overrides the default chooser (source.Controller) for
	// triggers that prompt someone other than the source's
	// controller. Nil means "use source.Controller". Runs under
	// g.mu — MUST NOT take public locks.
	Chooser func(ev Event, source *Card, g *Game) uuid.UUID

	// Trade declares what answering "yes" DOES: it trades the source
	// permanent for the object the trigger is about — Perplexing
	// Chimera's "you may exchange control of this creature and that
	// spell" (ADR 0104). Nothing in the engine reads it. It rides the
	// prompt to the wire as `trade_for` (PendingChoice.TradeSubject), so
	// a bot can weigh the trade instead of saying yes to every trigger
	// it controls, which is the heuristic's default for a "you may".
	Trade bool

	// ShowSubject declares that the prompt is about the one object the
	// built item names in Params.Object, or else the triggering event's
	// card — Lazav, Dimir Mastermind's "become a copy of that card"
	// (#4877), Cream of the Crop's entered creature — so the question can show
	// that card. Several such triggers at once each name their own, so
	// the chooser can tell the prompts apart. It is stamped on the item
	// as OptionalTrigger.Subject and rides the prompt to the wire as
	// `subject`, only while the card is face up in a public zone.
	// Nothing in the engine reads it.
	ShowSubject bool

	// BeforeStack marks a "may" that is not CR 603.5's: a choice the
	// rules make as the event happens, before the ability goes on the
	// stack. Miracle's "you may reveal this card as you draw it" (CR
	// 702.94a) is the one: the reveal is what makes the trigger. Such
	// a prompt is asked as the ability triggers and a "No" drops it
	// (queueTriggerPromptLocked). Every other "you may" is asked as the
	// ability resolves (#2494).
	BeforeStack bool
}

// triggerHarvester is the process-lifetime listener that
// auto-announces triggered abilities. Stateless; reads g state and
// the catalog hook on every event. Registered at NewGame next to
// layerVersionBump.
type triggerHarvester struct{}

// OnEvent walks the battlefield (and the LKI map for LTB events),
// collects matching catalog-declared TriggeredAbility entries, and
// appends the Build output onto g.PendingTriggers. Caller (the
// notifyListenersLocked path) holds g.mu in write mode.
//
// The harvester does NOT emit EventTrigger here — that event is the
// "added to PendingTriggers" breadcrumb and is emitted once per
// queued item below. EventTrigger lets downstream listeners observe
// trigger creation without polling the queue.
func (triggerHarvester) OnEvent(g *Game, ev Event) {
	if CatalogTriggers == nil {
		return
	}
	// Skip the harvester's own follow-on emits — EventTrigger is the
	// "queued onto PendingTriggers" breadcrumb. A trigger that fires
	// further triggers happens at resolution time, not at announce
	// time, so re-entry through EventTrigger here would just spam.
	if ev.Kind == EventTrigger {
		return
	}
	// ADR 0093 PR 3, CR 603.6a: an enters-the-battlefield ability
	// "triggers when a permanent enters", looking at the permanent as it
	// exists on the battlefield — with the continuous effects that apply
	// to it. The one that matters here is a layer-6 GRANT: a creature
	// entering under Cryptolith Rite or Dionus already has the granted
	// abilities, including a granted "when this creature enters", and
	// its layer cache is still unset (nil — printed) at the moment the
	// entry announces itself. So the ETB harvest catches the layers up
	// first. Only for EventETB, and only when something is stale: the
	// entry has already landed every card it moves, so the board the
	// pass reads is the one the next reader would have recomputed
	// anyway. The recompute's own control-change events are emitted
	// after its store (recomputeLayersLocked), so a nested harvest finds
	// the cache clean.
	if ev.Kind == EventETB {
		g.RecomputeLayersIfStaleLocked()
	}
	// #3862: the same for a spell just cast and a card that just moved
	// between two zones off the battlefield, while a static gives such
	// objects types or colours (zone_layers.go): "whenever you cast an
	// enchantment spell" (Dusty Parlor) has to see the creature spell
	// Secret Arcade made an enchantment, and the move cleared the
	// object's stamp (CR 400.7). Neither touches the battlefield, so the
	// pass reads the board the next reader would have recomputed.
	if (ev.Kind == EventCast || (ev.OldZone != "" && ev.NewZone != "" && ev.OldZone != ev.NewZone &&
		ev.OldZone != ZoneBattlefield && ev.NewZone != ZoneBattlefield)) && zoneLayerStaticIsLiveLocked(g) {
		g.RecomputeLayersIfStaleLocked()
	}
	pass := g.newHarvestPassLocked(ev)
	g.harvestDepth++
	defer func() { g.harvestDepth-- }()
	g.harvestFromZone(&pass, g.Battlefield)
	// #623 / CR 114.3: an emblem's triggered abilities function in the
	// command zone. One more zone into the same walk — see emblem.go.
	g.harvestFromEmblemsLocked(&pass)
	// ADR 0203 / CR 309.4c: a dungeon card's room abilities function in
	// the command zone, and trigger as the venture marker moves.
	g.harvestFromDungeonsLocked(&pass)
	// ADR 0216 §6 / CR 901.7: a face-up plane's triggered abilities
	// function in the command zone.
	g.harvestFromPlanesLocked(&pass)
	// #925: abilities that declared another zone (CR 113.6) — a
	// graveyard card's "when you cycle this card", suspend's exile
	// countdown. Indexed at Register, so an event kind nothing
	// watches from another zone costs one map lookup and no walk.
	// See trigger_zones.go.
	g.harvestFromDeclaredZones(&pass)
	// S28: "When you cast this spell, ..." — cascade. The source is
	// the spell that was just announced, which is on the stack and
	// invisible to the battlefield scan above. Narrow on purpose:
	// only EventCast, only the one card the event names, and only
	// abilities that declared FromStack.
	if ev.Kind == EventCast && ev.CardID != uuid.Nil {
		g.harvestCastFromStack(&pass)
		g.harvestOtherCastsFromStackLocked(&pass)
	}
	// S8-27: "Whenever this spell is countered or fizzles" (Trial and
	// Error): the spell's own FromStack triggers watching the event that
	// names it. A fizzle (CR 608.2b) is emitted while the card is still on
	// the stack; a counter is emitted once it has left, so the spell is
	// read from its last-known information (CR 608.2h).
	if ev.Kind == EventFizzle && ev.CardID != uuid.Nil {
		g.harvestCastFromStack(&pass)
	}
	if ev.Kind == EventCounterSpell && ev.CardID != uuid.Nil {
		g.harvestCounteredSpellLocked(&pass)
	}
	// LTB-style events: the source has already moved off the
	// battlefield, so harvestFromZone(BF) won't find it. The card
	// lives in its destination zone now (graveyard / exile / hand);
	// the harvester finds it there and pulls battlefield
	// characteristics from the LKI snapshot.
	if ev.Kind == EventLTB && ev.CardID != uuid.Nil {
		g.harvestLTB(&pass)
	}
	// S23: watchers that left the battlefield EARLIER IN THIS SAME
	// event — the Blood Artist that was wiped alongside the creatures
	// it is supposed to see die. harvestFromZone cannot find them
	// (they are off the battlefield) and harvestLTB is about the one
	// card whose death is being reported, so a wipe needs its own
	// pass. No-op unless a simultaneous batch is open.
	g.harvestSimultaneousExitLocked(&pass)
	// The last-known snapshot goes only now: a watcher that left earlier in
	// the same event is asked by the pass above, and its trigger has to name
	// the permanent that left, not the card it became (Reyhan, Last of the
	// Abzan wiped with the creature whose counters she reads).
	if ev.Kind == EventLTB && ev.CardID != uuid.Nil {
		delete(g.lastKnownBattlefield, ev.CardID)
		delete(g.lastKnownTriggerIdentity, ev.CardID)
		delete(g.lastKnownCounters, ev.CardID)
	}
	// #6201, CR 603.10b: a permanent's own "whenever this phases out",
	// which the battlefield walk cannot find once it has phased out.
	g.harvestPhasedOutSelfLocked(&pass)
	// S82 GAP10, CR 603.10a: a card's own "when this card leaves your
	// graveyard", asked of the card where it went.
	g.harvestLeftGraveyardSelfLocked(&pass)
	// #663: event-conditioned delayed triggers — "when you next cast
	// an instant or sorcery spell this turn, copy that spell" (CR
	// 603.7b). Checked LAST, after every zone walk, so the delayed
	// list sees the event exactly once and the first match fires it
	// and removes it. One hook, one place, no per-card case. See
	// delayed.go and the 2026-09-18 amendment to ADR 0026.
	g.fireEventDelayedTriggersLocked(&pass)
	// ADR 0107 §1, CR 603.8 (owner decision 1): a state trigger
	// triggers as soon as the game state matches it, so the board this
	// event left behind is asked too — after every event trigger above
	// has been harvested. See state_triggers.go.
	g.stateTriggersAfterEventLocked()
}

// harvestFromZone is the per-zone scan used for "live" triggers (ETB,
// cast, draw, combat damage, upkeep). For every battlefield card with
// a TriggeredAbility whose Watches contains ev.Kind, run AppliesTo
// then Build and queue the result.
func (g *Game) harvestFromZone(pass *harvestPass, z *Zone) {
	ev := pass.ev
	if z == nil || CatalogTriggers == nil {
		return
	}
	// The battlefield's abilities are a permanent's. The same walk over
	// an emblem zone (harvestFromEmblemsLocked) is not: CR 114.4.
	origin := triggerOfNonPermanent
	if z == g.Battlefield {
		origin = triggerOfPermanent
	}
	walked := len(z.Cards)
	for i := 0; i < walked; i++ {
		// The walk is read-only (#2608). If a trigger's AppliesTo or the
		// dispatch behind a match moved a permanent, the indices below no
		// longer line up with the cards the walk started with: stop here
		// rather than index past the slice, and say so loudly in tests.
		if len(z.Cards) != walked {
			harvestWalkMutated(z, walked, i)
			return
		}
		card := &z.Cards[i]
		if z == g.Battlefield && card.InstanceID == g.mixedEntry && isBattlefieldExitEvent(ev) {
			continue
		}
		// During a simultaneous exit the live card may already have lost a
		// continuous effect because another batch member moved. Triggers see
		// the shared pre-exit snapshot instead (the card can still be in the
		// battlefield while this particular event is harvested).
		source := card
		if isBattlefieldExitEvent(ev) {
			if batch, ok := g.simultaneousExitCardLocked(card.InstanceID); ok {
				source = &batch
			}
		}
		// TriggersForCard: a permanent under a CR 613.1f
		// ability-removing effect has no triggered abilities to
		// harvest, and neither has one whose designation gate is
		// unsatisfied — an unsolved Case's "Solved — whenever …" is
		// not a trigger that exists (ADR 0071). Off the battlefield
		// the key degrades to CatalogKey exactly.
		triggers := triggersOf(source)
		if len(triggers) == 0 {
			continue
		}
		lki := source.Effective()
		for _, t := range triggers {
			// #925: an ability that declared another zone does not
			// fire from the battlefield as well.
			if !TriggerWatchesFromZone(t, ZoneBattlefield) {
				continue
			}
			if !triggerWatches(t.Watches, ev.Kind) {
				continue
			}
			if t.AppliesTo != nil && !t.AppliesTo(ev, source, lki, g) {
				continue
			}
			if t.EventTargetIsGrantActivator && !eventTargetIsGrantActivator(t, source, ev) {
				continue
			}
			g.harvestMatchLocked(pass, *source, lki, t, origin)
		}
	}
}

// harvestInvariantHook is the test hook for a harvest walk that changed
// its own zone (#2608). Production leaves it nil and logs; the package
// tests install a panic, as the card-index cross-check does.
var harvestInvariantHook func(msg string)

// SetHarvestInvariantHook installs the hook; nil restores log-only.
func SetHarvestInvariantHook(f func(msg string)) { harvestInvariantHook = f }

// harvestWalkMutated reports a zone that changed size while
// harvestFromZone was walking it. Trigger harvesting is read-only: an
// ability is queued, never carried out, so reaching this is an ordering
// bug in whatever ran under the walk, not something to absorb.
func harvestWalkMutated(z *Zone, walked, at int) {
	msg := fmt.Sprintf("harvestFromZone: zone changed from %d to %d cards during the walk (at index %d)", walked, len(z.Cards), at)
	if harvestInvariantHook != nil {
		harvestInvariantHook(msg)
		return
	}
	slog.Error(msg)
}

// harvestCastFromStack fires the FromStack triggers of the spell
// named by an EventCast — cascade's "when you cast this spell" — or by
// its own EventFizzle (S8-27).
//
// Finds the one card the event names in the stack zone rather than
// walking it, because "this spell" means exactly that object: a
// second cascading spell already on the stack under this one does
// not re-trigger when something is cast above it.
//
// Caller must hold g.mu in write mode.
func (g *Game) harvestCastFromStack(pass *harvestPass) {
	ev := pass.ev
	if g.Stack == nil || CatalogTriggers == nil {
		return
	}
	for i := range g.Stack.Cards {
		card := &g.Stack.Cards[i]
		if card.InstanceID != ev.CardID {
			continue
		}
		lki := card.Effective()
		// S82 GAP7 (#6479): and the cast triggers a perpetual grant gave it.
		rows := append(triggersOf(card), perpetualFromStackTriggersOf(card)...)
		for _, t := range rows {
			if !t.FromStack || !triggerWatches(t.Watches, ev.Kind) {
				continue
			}
			if t.AppliesTo != nil && !t.AppliesTo(ev, card, lki, g) {
				continue
			}
			g.harvestMatchLocked(pass, *card, lki, t, triggerOfSpell)
		}
		if ev.Kind != EventCast {
			return
		}
		// #3245: casualty's copy is the engine's, read off the record.
		g.harvestCasualtyLocked(pass, card, lki)
		// #4690: and conspire's, the same way.
		g.harvestConspireLocked(pass, card, lki)
		// And the replicate a permanent gave the spell (CR 702.56a).
		g.harvestGrantedReplicateLocked(pass, card, lki)
		return
	}
}

// harvestOtherCastsFromStackLocked fires the FromStackOnOtherCasts
// triggers of every spell on the stack other than the one the cast event
// names (S9-22, Summitfest Closing Ceremony's covercast). A spell's
// triggers are read off the spell as it is (its rows and its layered
// view); an ability on the stack is not a spell and has none.
//
// Caller must hold g.mu in write mode.
func (g *Game) harvestOtherCastsFromStackLocked(pass *harvestPass) {
	ev := pass.ev
	if g.Stack == nil || CatalogTriggers == nil {
		return
	}
	for i := range g.Stack.Cards {
		card := &g.Stack.Cards[i]
		if card.InstanceID == ev.CardID {
			continue
		}
		if item := g.StackMeta[card.InstanceID]; item == nil || item.Kind != StackItemSpell {
			continue
		}
		var lki Characteristic
		read := false
		for _, t := range triggersOf(card) {
			if !t.FromStackOnOtherCasts || !triggerWatches(t.Watches, ev.Kind) {
				continue
			}
			if !read {
				lki, read = card.Effective(), true
			}
			if t.AppliesTo != nil && !t.AppliesTo(ev, card, lki, g) {
				continue
			}
			g.harvestMatchLocked(pass, *card, lki, t, triggerOfSpell)
		}
	}
}

// harvestCounteredSpellLocked fires the FromStack triggers that watch
// EventCounterSpell of the spell the event names, read from the spell as it
// last existed on the stack (S8-27, Trial and Error's "whenever this is
// countered"). The counter has already moved the card, so the stack scan
// cannot find it; a spell with no record is not answered.
//
// Caller must hold g.mu in write mode.
func (g *Game) harvestCounteredSpellLocked(pass *harvestPass) {
	ev := pass.ev
	if CatalogTriggers == nil {
		return
	}
	card, _, ok := g.lastKnownSpellLocked(ev.CardID)
	if !ok {
		return
	}
	lki := card.Effective()
	for _, t := range triggersOf(&card) {
		if !t.FromStack || !triggerWatches(t.Watches, ev.Kind) {
			continue
		}
		if t.AppliesTo != nil && !t.AppliesTo(ev, &card, lki, g) {
			continue
		}
		g.harvestMatchLocked(pass, card, lki, t, triggerOfSpell)
	}
}

// dispatchTriggerLocked takes a matched TriggeredAbility from
// "AppliesTo said yes" to either a queued prompt or an item on
// PendingTriggers:
//
//  1. Targeted (Targets != nil) with no legal target right now →
//     the trigger is removed without any prompt (CR 603.3d).
//  2. OptionalPrompt with BeforeStack (miracle's reveal) → the yes/no
//     prompt; on "yes" the flow re-enters here at step 3 via
//     ResolveTriggerPrompt. Every other optional trigger goes on through
//     3–5 and asks its CR 603.5 "you may" as it resolves (#2494).
//  3. Modal (Modes != nil) → mode_pick prompt (CR 603.3c); on the
//     answer the flow re-enters at step 4 via ResolveModePick.
//  4. Targeted → the pick_target walk, one prompt per clause of the
//     announcement; on the last pick, Build runs and the chosen refs
//     are stamped onto the item.
//  5. Otherwise Build → queue.
//
// Caller must hold g.mu. Added in S20 sub-PR 2; step 3 and the
// multi-clause walk in step 4 by #764.
func (g *Game) dispatchTriggerLocked(ev Event, source Card, lki Characteristic, t TriggeredAbility) {
	if t.OncePerBatch && !g.oncePerBatchAllowsLocked(ev.Batch, source.InstanceID, oncePerBatchKeyLocked(t, ev, &source, g)) {
		return
	}
	g.dispatchTriggerInstanceLocked(ev, source, lki, t, doublerRef{})
}

// harvestMatchLocked fixes the additional-instance count at the moment this
// ability triggered, before prompts or items are queued.
//
// #1735: a suppressor is asked first (trigger_suppression.go). If the
// event does not cause this ability to trigger, there is nothing to
// count: the doublers are not asked, the once-per-batch slot is not
// spent, and no instance, prompt or target pick is made.
func (g *Game) harvestMatchLocked(pass *harvestPass, source Card, lki Characteristic, t TriggeredAbility, origin triggerOrigin) {
	// CR 805.4d (ADR 0248 §7): a repeat of the team's step event does
	// not trigger an ability again unless it refers to that player
	// (team_step_events.go).
	if g.teamStepEchoDropsLocked(pass.ev, source, t) {
		return
	}
	// #2183: the batch is still growing, so the question "how much did
	// each player lose" is not answerable yet. Park the match; the
	// settle pass asks again with the final totals and comes back here
	// with pass.settled set.
	// #5487: a card's ability that works from another zone (CR 113.6) waits
	// for the batch too (Phoenix Chick's graveyard "attack with three or more
	// creatures"); an emblem's does not.
	if t.AtBatchEnd != nil && !pass.settled && t.Key != "" &&
		(origin == triggerOfPermanent || (origin == triggerOfNonPermanent && len(t.Zones) > 0)) {
		g.stageBatchEndTriggerLocked(pass.ev, source.InstanceID, t.Key, t.AtBatchEnd.group(pass.ev))
		return
	}
	if g.triggerSuppressedLocked(pass, source, lki, &t, origin) {
		return
	}
	// CR 801.7 (ADR 0250 §11): under a limited range of influence an
	// ability triggers only on an event entirely within its source's
	// controller's range.
	if !g.triggerEventInInfluenceLocked(pass.ev, source) {
		return
	}
	// #3933, CR 603.4: "if it wasn't put onto the battlefield with this
	// ability" — the entry this ability made itself does not trigger it.
	if t.NotPutByThisAbility && enteredWithThisAbility(pass.ev, &source, t) {
		return
	}
	if t.OncePerBatch && !g.oncePerBatchAllowsLocked(pass.ev.Batch, source.InstanceID, oncePerBatchKeyLocked(t, pass.ev, &source, g)) {
		return
	}
	occurrences := 1
	if t.PerCounter != "" {
		occurrences = g.counterPlacedDeltaLocked(pass.ev, t.PerCounter)
	}
	if t.PerCounterRemoved != "" {
		occurrences = g.counterRemovedDeltaLocked(pass.ev, t.PerCounterRemoved)
	}
	if occurrences < 1 {
		return
	}
	// #5245: "This ability triggers only once." One instance, the
	// first time only, and no doubler's extra (trigger_only_once.go).
	if t.OnlyOnce {
		if !g.claimTriggerOnlyOnceLocked(&source, t.Key, t.OnlyTimes) {
			return
		}
		g.dispatchTriggerInstanceLocked(pass.ev, source, lki, t, doublerRef{})
		return
	}
	g.noteHarvestedLocked(&source, t.Key)
	extra := g.triggerDoublersLocked(pass, source, lki, t, origin)
	asks := g.triggerTapAsksLocked(pass, source, lki, t, origin)
	for n := 0; n < occurrences; n++ {
		g.dispatchTriggerInstanceLocked(pass.ev, source, lki, t, doublerRef{})
		for _, d := range extra {
			g.dispatchTriggerInstanceLocked(pass.ev, source, lki, t, d)
		}
		// S11-05: a doubler that asks first (trigger_tap_ask.go). The
		// context is read here, while the event's last-known information
		// is still there, and travels with the question.
		for _, a := range asks {
			g.askTriggerTapLocked(g.instanceTriggerContextLocked(pass.ev, source, t), source, lki, t, a)
		}
	}
}

func (g *Game) dispatchTriggerInstanceLocked(ev Event, source Card, lki Characteristic, t TriggeredAbility, doubledBy doublerRef) {
	g.dispatchTriggerFromContextLocked(g.instanceTriggerContextLocked(ev, source, t), source, lki, t, doubledBy)
}

// instanceTriggerContextLocked is the context one instance of t carries.
//
// #1223: the triggering event, read into a value HERE and carried from
// here on. This is the last moment the CR 603.10 last-known-information
// snapshot of the object the event was about is still in
// lastKnownBattlefield — OnEvent deletes it once the watchers have been
// asked — so a context built any later would be missing exactly the half
// a dies-trigger needs.
//
// Caller must hold g.mu.
func (g *Game) instanceTriggerContextLocked(ev Event, source Card, t TriggeredAbility) TriggerContext {
	tc := g.triggerContextLocked(ev)
	if t.StampColorsAmongYours {
		tc.ColorsAmongYours = g.colorsAmongPermanentsLocked(source.Controller)
	}
	if t.SubjectIsEventSource {
		// #3033: the subject is the object that caused the event
		// (the creature that dealt the damage), read here for the
		// same reason the event's own object is.
		tc.Object = g.objectSnapshotLocked(ev.Source)
	}
	tc.AboutPlayer = g.stepTriggerAboutPlayerLocked(ev, source)
	return tc
}

// dispatchTriggerFromContextLocked is the rest of an instance's dispatch,
// from its context: also where an instance a doubler asked for joins
// (trigger_tap_ask.go).
//
// Caller must hold g.mu.
func (g *Game) dispatchTriggerFromContextLocked(tc TriggerContext, source Card, lki Characteristic, t TriggeredAbility, doubledBy doublerRef) {
	// CR 603.3d, checked before any prompt: an ability whose target
	// clause cannot be filled is never put on the stack, so nobody is
	// asked a question whose only answer is "nothing happens".
	// #764: every REQUIRED clause of the statement, not just the
	// first, and for a modal ability the question is instead whether
	// Min options remain choosable (choosableModeOptionsLocked).
	// #662: `source` is the value copy of the permanent whose ability
	// this is, which is the object CR 702.16b tests the quality
	// against — not its controller.
	src := SourceObject(source.Controller, &source).WithTrigger(tc)
	spec := g.triggerTargetsLocked(t, tc, &source)
	// The answer is only final once the event is over: a card that is
	// still on its way to a graveyard is a legal target by the time the
	// ability goes on the stack (trigger_target_timing.go).
	if t.Modes == nil && spec != nil {
		steps := AnnouncedClauses(spec, nil, nil)
		if g.anyClauseUnfillableLocked(src, steps) && !g.unfillableClausesMayFillLocked(src, steps) {
			return
		}
	}
	// ADR 0097: the ability's own "hasn't been chosen" memory is part
	// of the same question — an instance left with too few unused
	// modes is removed here, before any prompt (CR 700.2b).
	if t.Modes != nil &&
		!EnoughChoosableModes(len(g.choosableModeOptionsLocked(src, t.Modes, ModeAbilityOf(source, t.Key))), t.Modes) {
		return
	}
	// CR 603.5: an optional trigger goes on the stack like any other
	// and asks its "you may" as it resolves (optional_trigger.go). Only
	// a choice made before the ability triggers is asked here.
	if t.OptionalPrompt != nil && t.OptionalPrompt.BeforeStack {
		g.queueTriggerPromptLocked(tc, source, lki, t, doubledBy)
		return
	}
	g.buildOrPickTriggerLocked(tc, source, lki, t, doubledBy, nil)
}

// buildOrPickTriggerLocked is the announcing half of the dispatch: the
// mode prompt for a modal trigger, then the target walk for a targeted
// one, then Build.
//
// `modes` is nil on the way in and carries the CR 603.3c answer on
// the way back through ResolveModePick — which is what makes the
// mode choice happen exactly once, before targets, and never for an
// ability that has none. Caller must hold g.mu.
func (g *Game) buildOrPickTriggerLocked(tc TriggerContext, source Card, lki Characteristic, t TriggeredAbility, doubledBy doublerRef, modes []int) {
	if !t.builds() {
		return
	}
	// CR 603.3c: modes first. An untargeted modal trigger (Black
	// Mark, Gala Greeters) takes this path too — the prompt is the
	// only thing between the harvest and the stack.
	if t.Modes != nil && modes == nil {
		if !g.queueModePickLocked(tc, source, lki, t, doubledBy) {
			// Fewer choosable options than Min: CR 603.3d removes the
			// ability rather than asking an unanswerable question.
			return
		}
		return
	}
	spec := g.triggerTargetsLocked(t, tc, &source)
	steps := bindTriggerModeStepsCastX(t, &source, AnnouncedClauses(spec, t.Modes, modes))
	if len(steps) > 0 {
		g.queuePickTargetLocked(tc, source, lki, t, doubledBy, modes, steps, spec)
		return
	}
	item := g.buildTriggerItemLocked(t, tc.Event, source, lki)
	if item == nil {
		return
	}
	item.Modes = append([]int(nil), modes...)
	item.modeSpec = t.Modes
	item.DoubledBy, item.DoubledByName = doubledBy.id, doubledBy.name
	stampTriggerContext(item, t, tc)
	stampTriggerSource(item, source, tc)
	g.placeAnnouncedTriggerLocked(item, tc)
}

// stampTriggerContext puts the triggering event on the item the
// harvester built (#1223).
//
// Here rather than inside Build, and that is the point of the field:
// Build is CATALOG code, ~2,200 declarations of it, and every one
// would have had to remember. The two sites that call Build call this
// immediately afterwards, so a card that declares a trigger gets the
// event on its item whether or not its author thought about it.
//
// An item that set its own context is left alone — a Build that
// constructs a trigger ABOUT a different event than the one that
// fired it has said something this cannot improve on.
//
// An ability that WATCHES NOTHING is left alone too, and that is the
// CR 603.12 reflexive trigger: QueueReflexiveTriggerForEffect hands
// the dispatch a synthetic EventResolve describing the resolution
// that created the trigger, precisely because there was no triggering
// event. Stamping that would tell a card its trigger fired off a
// resolution and hand it a snapshot of the parent's source, and both
// would be lies. Empty Watches is the fact rather than a flag: the
// harvester refuses to fire an ability that declares none, so
// anything that reaches here with none did not come from an event.
//
// The one context stamped with no event is a state trigger's about one
// of several objects (#1858, Bomb Squad's "Whenever a creature has four
// or more fuse counters on it"): its Object names the creature, which is
// both what the effect acts on and what the CR 603.8 latch reads
// (state_triggers.go).
func stampTriggerContext(item *StackItem, t TriggeredAbility, tc TriggerContext) {
	if item == nil || item.Trigger != nil {
		return
	}
	fromEvent := tc.Fired() && len(t.Watches) > 0
	aboutObject := t.State != "" && tc.Object != nil
	if !fromEvent && !aboutObject {
		return
	}
	item.Trigger = cloneTriggerContext(&tc)
}

// stampTriggerSource names the OBJECT a harvested trigger came from
// on the item Build returned (#1418, CR 400.7) — the sibling of
// stampTriggerContext, at the same two call sites and for the same
// reason: ~2,200 catalog Builds would each have had to remember.
//
// `source` is the dispatch's VALUE copy of the source card, taken
// when the ability triggered and carried through every prompt frame,
// so its epoch is the object's even if the card has moved while an
// optional or target prompt was open. The one case the copy cannot
// answer is a trigger about its source's own departure ("when this
// dies"): the harvest reads that card in its new zone, and the object
// the ability belongs to is the permanent that left. The event's
// object snapshot already names that permanent (objectSnapshotLocked
// reads its battlefield epoch off the record), so when the event is
// about the source, its ref is the answer.
//
// Left alone: an item that already names its source object (a
// reflexive trigger inherits its parent's, a delayed trigger carries
// the one it was scheduled with), and an item whose Build pointed it
// at a card other than `source` — queueHarvestedTriggerLocked stamps
// that one from the board.
func stampTriggerSource(item *StackItem, source Card, tc TriggerContext) {
	if item == nil || item.SourceObject.ID != uuid.Nil ||
		source.InstanceID == uuid.Nil || item.SourceCardID != source.InstanceID {
		return
	}
	// ADR 0152 §3: CR 701.27f / 701.28e's reference point, off the
	// same value copy.
	item.SourceTurnOvers = source.TurnOvers
	if obj := tc.Object; obj != nil && obj.ID == source.InstanceID {
		item.SourceObject = obj.Ref()
		return
	}
	item.SourceObject = ObjectRef{ID: source.InstanceID, Epoch: source.ObjectEpoch}
}

// harvestLTB walks LTB triggers for a card whose battlefield exit
// just emitted EventLTB. The card now lives in its destination zone;
// look it up by ID and pull its battlefield characteristics from the
// LKI map. The caller clears the LKI entry once the watchers that left in
// the same event have been asked too — keeping it would leak across
// future events and re-fire stale triggers.
func (g *Game) harvestLTB(pass *harvestPass) {
	ev := pass.ev
	card := g.findCardByIDLocked(ev.CardID)
	if card == nil {
		return
	}
	source := g.withLastKnownTriggerIdentityLocked(*card)
	if batch, ok := g.simultaneousExitCardLocked(ev.CardID); ok {
		source = batch
	}
	lki, ok := g.lastKnownBattlefield[ev.CardID]
	if batch, inBatch := g.simultaneousExitCardLocked(ev.CardID); inBatch {
		lki, ok = batch.Effective(), true
	}
	// S24 layer 6 / ADR 0093 Decision 2: the key is read off the LKI
	// SNAPSHOT, not off the card. CatalogAbilityKey cannot answer here
	// — the permanent has already left the battlefield and
	// clearEffectiveCacheLocked has dropped its layer cache — and
	// CR 603.10a says an LTB trigger is judged on what the permanent
	// looked like while it was still there. A creature that died under
	// a Kenrith's Transformation has none of its OWN dies-triggers,
	// and that stays true for the beat between the death and the Aura
	// falling off; one that died carrying a granted "when this
	// creature dies" still has that one (AbilityKeyFromLKI composes
	// both halves).
	oracle := CatalogKey(source)
	if ok {
		oracle = AbilityKeyFromLKI(source, lki)
	}
	// #2075 (ADR 0113 §4): the dies keyword triggers — undying and
	// persist — read off the LAST-KNOWN ability list, before any
	// catalog key is asked for, so a permanent with no catalog entry
	// (a vanilla persist creature, a token) still has them, a granted
	// instance it died wearing counts, and one that died having lost
	// all abilities has none (CR 603.10a). Only with a real snapshot:
	// the missing-LKI fallback below has no ability list worth reading.
	var triggers []TriggeredAbility
	if ok {
		triggers = ltbKeywordTriggersFor(lki)
	}
	// TriggersForKey, not TriggersForCard: this path has already
	// chosen its key, and the designation gate is evaluated against
	// the SNAPSHOT for the same CR 603.10 reason — a Case that was
	// solved when it died has its solved dies-trigger, one that was
	// not does not. ADR 0071.
	if oracle != "" {
		triggers = append(triggers, TriggersForKey(oracle, source)...)
	}
	// ADR 0155's 2026-11-05 amendment: the triggered abilities a borrow
	// had lent it, read off the same snapshot (CR 603.10a) — Koh with a
	// chosen card's "when this creature dies" has it as Koh dies.
	if ok {
		triggers = append(triggers, borrowedLTBTriggersOf(lki)...)
	}
	if len(triggers) == 0 {
		return
	}
	if !ok {
		// Missing LKI is a programming error — every battlefield exit
		// is supposed to stamp the snapshot first. Fall back to the
		// post-move characteristics so the trigger still fires;
		// log-shaped EventEffectError surfaces the gap during dev.
		lki = source.Effective()
		g.EmitEvent(Event{
			Kind:     EventEffectError,
			Source:   ev.CardID,
			ErrorMsg: "S19: LTB trigger fired without LKI snapshot",
		})
	}
	for _, t := range triggers {
		// #925: an LTB trigger is a BATTLEFIELD ability read off the
		// permanent that just left (CR 603.10). An ability that
		// declared the graveyard is a graveyard ability, and the
		// declared-zone walk is the one that fires it — from the same
		// card, one event later in the same harvest, without the
		// battlefield LKI.
		if !TriggerWatchesFromZone(t, ZoneBattlefield) {
			continue
		}
		if !triggerWatches(t.Watches, ev.Kind) {
			continue
		}
		if t.AppliesTo != nil && !t.AppliesTo(ev, &source, lki, g) {
			continue
		}
		g.harvestMatchLocked(pass, source, lki, t, triggerOfPermanent)
	}
}

// queueHarvestedTriggerLocked appends a freshly-built StackItem to
// PendingTriggers and emits the EventTrigger breadcrumb. Mirrors the
// tail of AnnounceTrigger but does not take the lock (caller already
// holds g.mu) and does not validate playerID / sourceCardID — Build
// is trusted to populate those.
//
// Stamps a fresh ID if Build left one as uuid.Nil — Build callbacks
// typically don't bother minting an ID.
func (g *Game) queueHarvestedTriggerLocked(item *StackItem) {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	if item.Kind == "" {
		item.Kind = StackItemTriggered
	}
	// #1418: a trigger that reached the queue without naming its
	// source object (a game-built item, or a Build that pointed it at
	// another card) names the object its source is now.
	g.stampSourceObjectLocked(item)
	g.rememberChosenModeLocked(item)
	g.PendingTriggers = append(g.PendingTriggers, item)
	g.EmitEvent(Event{
		Kind:   EventTrigger,
		Actor:  item.Controller,
		Source: item.SourceCardID,
		Label:  item.Label,

		AboutPlayer: item.AboutPlayer(),
	})
}

// snapshotLKILocked records the source card's effective
// characteristics into lastKnownBattlefield just before a
// battlefield-exit move. Called from each LTB-emitting site in
// effect_api.go before the MoveCard call. No-op if cardID isn't on
// the battlefield (the source might already have left for an
// unrelated reason).
//
// Caller must hold g.mu in write mode. The map is initialised lazily.
func (g *Game) snapshotLKILocked(cardID uuid.UUID) {
	if cardID == uuid.Nil {
		return
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID != cardID {
			continue
		}
		if g.lastKnownBattlefield == nil {
			g.lastKnownBattlefield = make(map[uuid.UUID]Characteristic)
		}
		g.lastKnownBattlefield[cardID] = c.Effective()
		if g.lastKnownTriggerIdentity == nil {
			g.lastKnownTriggerIdentity = make(map[uuid.UUID]triggerIdentityLKI)
		}
		g.lastKnownTriggerIdentity[cardID] = triggerIdentityLKI{
			OracleID:         c.OracleID,
			TokenKey:         c.TokenKey,
			GrantedAbilities: copyStrings(c.GrantedAbilities),
			ActiveFace:       c.ActiveFace,
			AttachedTo:       c.AttachedTo,
			TextBox:          c.TextBox,
			TextWords:        c.TextWords.entries(),
			FaceDown:         leavingFaceDownKind(c),
		}
		// #1218: The Ozolith's "if it had counters on it" — snapshotted
		// here, before MoveCard's battlefield-exit cleanup zeroes
		// Card.Counters a line later. Deep-copied so the map that
		// survives is not the one MoveCard is about to nil out from
		// under it. Only allocated when there is something to carry,
		// so a counterless departure (almost all of them) costs
		// nothing.
		if len(c.Counters) > 0 {
			if g.lastKnownCounters == nil {
				g.lastKnownCounters = make(map[uuid.UUID]map[string]int)
			}
			g.lastKnownCounters[cardID] = copyStringIntMap(c.Counters)
		}
		return
	}
}

// leavingFaceDownKind is the CR 708.2 permanent state a departing
// permanent is in, for its trigger identity (#4845), or FaceDownNone
// for a face-up one.
func leavingFaceDownKind(c *Card) FaceDownKind {
	if c.faceDownPermanent() {
		return c.FaceDownKind
	}
	return FaceDownNone
}

// findCardByIDLocked finds the card with the given
// instance ID and returns a pointer into the slice (or nil if not
// found). Used by harvestLTB to locate a card whose zone is unknown
// to the harvester — the LTB destination depends on the cause
// (graveyard for destroy, exile for Path, hand for Unsummon).
//
// Caller must hold g.mu. Returns a pointer into the live slice;
// callers MUST NOT mutate the card through it (the harvester only
// reads).
func (g *Game) findCardByIDLocked(cardID uuid.UUID) *Card {
	// #1479: through the card index, not a walk of every zone.
	z, pos := g.locateCardLocked(cardID)
	if z == nil {
		return nil
	}
	return &z.Cards[pos]
}

// triggerWatches reports whether kinds contains kind. Linear scan;
// the typical TriggeredAbility watches one or two kinds, so a
// bitmask isn't worth the API friction.
func triggerWatches(kinds []EventKind, kind EventKind) bool {
	for _, k := range kinds {
		if k == kind {
			return true
		}
	}
	return false
}

// counterPlacedDeltaLocked is how many `kind` counters the
// EventCounterPlaced `ev` PUT on its target, or zero for a removal, a
// different kind or a different event. The event carries only the
// post-change total; the total before it is counterCountBeforeLocked.
//
// Caller must hold g.mu.
func (g *Game) counterPlacedDeltaLocked(ev Event, kind string) int {
	if ev.Kind != EventCounterPlaced || ev.Label != kind {
		return 0
	}
	return max(0, ev.Amount-g.counterCountBeforeLocked(ev))
}

// counterRemovedDeltaLocked is how many `kind` counters the
// EventCounterPlaced `ev` TOOK OFF its target, or zero for a placement,
// a different kind or a different event — counterPlacedDeltaLocked's
// mirror (#2466).
//
// Caller must hold g.mu.
func (g *Game) counterRemovedDeltaLocked(ev Event, kind string) int {
	if ev.Kind != EventCounterPlaced || ev.Label != kind {
		return 0
	}
	return max(0, g.counterCountBeforeLocked(ev)-ev.Amount)
}

// CounterCountBeforeForEffect is counterCountBeforeLocked for the
// catalog: how many of an EventCounterPlaced's kind its target had just
// before that event changed the count. Caller must hold g.mu.
func (g *Game) CounterCountBeforeForEffect(ev Event) int {
	return g.counterCountBeforeLocked(ev)
}

// counterCountBeforeLocked is how many counters of ev's kind (Label)
// the EventCounterPlaced `ev` found on its target (Target): the
// post-change total of the most recent earlier EventCounterPlaced for
// the same card and kind, or zero when there is none since the card
// last moved to a zone other than the battlefield. It is the one walk
// behind every "how many did this event put on / take off" (#4865).
//
// WHERE THE WALK STOPS. A card keeps its InstanceID across zones, but
// one that moves is a new object with no memory of its previous
// existence (CR 400.7), and the counters it had cease to exist without
// being removed (CR 122.2), so the count starts again at zero. The
// boundary is the move that ENDED the previous existence — EventLTB,
// a cast (EventCast, to the stack) or any EventZoneMove whose
// destination is not the battlefield — and NOT the arrival. "Enters
// with" counters (CR 614.1c) are placed after the card lands but
// before its entering EventZoneMove (or EventTokenCreated) and EventETB
// are logged, so a walk that stopped at the arrival never saw them: the
// first counter removed from a creature that entered with three +1/+1
// counters read as two put on it and none removed.
// Walking past the arrival to the departure sees the entry placements,
// and stops before anything a previous object had.
//
// Caller must hold g.mu.
func (g *Game) counterCountBeforeLocked(ev Event) int {
	for i := len(g.Events) - 1; i >= 0; i-- {
		prev := &g.Events[i]
		if prev.Seq >= ev.Seq {
			continue
		}
		if prev.Kind == EventCounterPlaced && prev.Target == ev.Target && prev.Label == ev.Label {
			return prev.Amount
		}
		if prev.CardID != ev.Target {
			continue
		}
		switch prev.Kind {
		case EventLTB:
			return 0
		case EventZoneMove, EventCast:
			if prev.NewZone != ZoneBattlefield {
				return 0
			}
		}
	}
	return 0
}

// StateWatch is the declared read of a state trigger's condition
// (TriggeredAbility.StateWatch, #8153). ControlsNo is "when you control
// no <permanents matching the query>" (Covetous Dragon's artifacts,
// Barbarian Outcast's Swamps), read through the source's text (CR
// 612.2); Other excludes the source itself ("no other creatures").
//
// The state becomes true only when a permanent matching the query that
// the source's controller controls stops being one: it leaves the
// battlefield, changes controller, or loses a characteristic the query
// reads. A permanent entering, or anything done to another player's
// permanents, a life total or a hand, can't make it true.
type StateWatch struct {
	ControlsNo PermanentQuery
	Other      bool
}
