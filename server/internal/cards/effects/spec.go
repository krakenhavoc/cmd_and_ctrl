// Package effects is the S14 card-effect catalog: declarative Forge-
// style specifications for the ~30 starter Commander cards that
// resolve automatically on the stack. Entries are keyed by Scryfall
// ID, registered at package init() time in one-file-per-card under
// this directory.
//
// Design pillars (pinned in docs/decisions/0010-card-effect-catalog.md):
//   - Declarative DSL in Go structs, no oracle-text parsing.
//   - Opt-in per Scryfall ID — non-catalog cards keep today's manual
//     sandbox posture.
//   - Effects run under the resolution write lock; primitives call
//     *Locked helpers on game.Game only. A primitive that calls a
//     public locking mutator deadlocks — enforce via review, Go can't
//     encode "locked context" at the type level.
//   - Events emitted per primitive application (see game.EmitEvent).
//
// This file declares the Spec type. Registry, Context, and primitive
// types live in neighbouring files.
package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spec is the canonical declaration for one card in the catalog.
// Populated once at package init() time via Register; looked up at
// resolution time via Lookup. Absence in the registry ⇒ non-catalog
// ⇒ today's manual sandbox behaviour.
type Spec struct {
	// OracleID is the Scryfall oracle-level card identifier — stable
	// across printings (every printing of Lightning Bolt shares one
	// oracle_id). Required. The registry panics if two Specs collide
	// on this key so a copy-paste duplicate fails at server boot
	// (the earliest, most visible failure mode).
	OracleID string

	// Name is the human-readable card name. Present in the Spec so
	// logs / panics / tests have a nice handle without bouncing
	// through the Scryfall index.
	Name string

	// OnResolve runs when the spell's stack item resolves (after
	// target re-check, before zone routing). Nil means "no effect
	// on resolve" — the card still routes to the battlefield /
	// graveyard per type, but no automation fires. Typical usage
	// for vanilla creatures with no ETB triggers (Birds of Paradise
	// in S14).
	//
	// Returning an error emits an EffectError event and allows
	// resolution to continue — partial failure does not wedge the
	// stack.
	OnResolve func(item *game.StackItem, ctx *Context) error

	// AsEnters runs synchronously as the permanent enters the
	// battlefield, inside the entry path and OFF the stack. It is
	// the CR 614.12 slot — "As this permanent enters, choose a
	// creature type" (ChooseCreatureTypeAsEnters) — and nothing
	// else belongs here: an "as enters" clause is not a triggered
	// ability, nobody gets a response window, and that is correct.
	//
	// A printed "When ~ enters" is a trigger and goes in Triggered
	// watching EventETB, so it uses the stack and can be answered.
	// This slot used to be called OnETB and was used for both until
	// #578 (Discussion #560); the rename is the guard against that
	// coming back.
	//
	// The Context carries no stack item (Item is nil), so read the
	// controller off the card, not off ctx.Controller(). Nil for
	// nearly every card.
	AsEnters func(card *game.Card, ctx *Context) error

	// AsEntersOthers is an "as this enters" clause that changes OTHER
	// objects — Ixidron's "As this creature enters, turn all other
	// nontoken creatures face down." (#3862). It is part of the entry
	// (CR 614.1c), so the engine runs it after the permanent has landed
	// and BEFORE any event announces its arrival: nothing, not even a
	// "whenever another creature enters" ability of one of the objects
	// it changes, ever sees the board in between. The permanents
	// entering at the same time are on the battlefield but are not
	// "other" ones that were there: ask ctx.Game.ArrivingForEffect and
	// leave them alone. Same contract as AsEnters otherwise (off the
	// stack, Item is nil). Nil for nearly every card.
	AsEntersOthers func(card *game.Card, ctx *Context) error

	// AsAnotherEnters is an "As a <kind> enters" clause of this permanent
	// that applies to ANOTHER permanent's entry (Naming Screen's "As a
	// creature token you control enters, name it using up to four
	// letters", S11-14): `source` is this permanent, `entering` the one
	// entering, which is already on the battlefield. The clause decides
	// whether the entering permanent is of its kind. Run for every entry
	// while this permanent is on the battlefield (CR 614.12: it already
	// exists), as AsEnters runs, so a choice it asks is queued. Same
	// contract as AsEnters otherwise (Item is nil). Nil for nearly every
	// card.
	AsAnotherEnters func(source, entering *game.Card, ctx *Context) error

	// AsTransformsInto is the face's "As this permanent transforms
	// into <this face>, …" clause (Sephiroth, One-Winged Angel's Super
	// Nova), declared on the Spec of the face being turned TO — a back
	// face's "<oracle_id>#1" entry. The engine's in-place transform
	// runs it whatever effect asked for the transform, off the stack,
	// as the permanent turns over: the transform twin of AsEnters, and
	// under the same contract (Item is nil, so read the controller off
	// the card). A permanent that ENTERS transformed never runs it,
	// because it never transformed. #1574, ADR 0079 amendment
	// 2026-09-24.
	AsTransformsInto func(card *game.Card, ctx *Context) error

	// AsAttached is the permanent's "As this <permanent> becomes
	// attached to a creature, …" clause (Dinosaur Headdress, #2709): a
	// static ability that applies as the attach happens, run by the
	// engine's one attach verb (game.AttachForEffect) whatever made the
	// attach — equip, an enters trigger, a moving effect — and not for
	// a re-attach to the creature it is already on (CR 701.3c). Same
	// contract as AsEnters: off the stack, Item is nil, the host is
	// card.AttachedTo.
	AsAttached func(card *game.Card, ctx *Context) error

	// OffBattlefield is the card's own "As long as this card isn't on
	// the battlefield, it's a 1/1 Insect creature in addition to its
	// other types" (Grist, the Hunger Tide, #5427): the types and
	// subtypes it adds and the power and toughness it has in a hand, a
	// library, a graveyard, exile, the command zone and on the stack
	// (CR 113.6c). Data, read by the type, subtype and power/toughness
	// readers for a card that is not on the battlefield
	// (game/off_battlefield_self.go); on the battlefield the card is
	// its printed self. Nil for every other card.
	OffBattlefield *game.OffBattlefieldSelf

	// AllZonesSelf is the card's own conditional characteristics in every
	// zone, "as long as this card's intensity is 3 or more, it has base
	// power and toughness 4/4, has flying and vigilance, and is named
	// Radiant Swan" (Awestruck Cygnet, S10-01): Register builds the
	// battlefield half as the card's statics on itself and files the
	// record for the other zones (game/all_zones_self.go). Nil for every
	// other card.
	AllZonesSelf *game.AllZonesSelf

	// StartingLoyalty is the loyalty counter count a planeswalker
	// enters the battlefield with. 0 means "not a planeswalker" or
	// "planeswalker with 0 starting loyalty" (which the SBA would
	// immediately kill — never the real case). The resolution path
	// stamps this via AddCounter when the card crosses into the
	// battlefield. Used by The Wandering Emperor in S14.
	StartingLoyalty int

	// TargetMode tells the client what to prompt for at cast time.
	// Serialized to CardView.target_mode so the Svelte cast flow
	// can enter a targeting state before firing cast_spell with
	// populated targets[]. Empty string means "no target prompt,
	// cast immediately." Valid values:
	//
	//   ""             no prompt (Pyroclasm, Wrath, vanilla permanents)
	//   "any"          player / creature / planeswalker / battle
	//                  (Lightning Bolt, Shock, Helix)
	//   "player"       seated player only
	//   "creature"     battlefield creature only
	//   "stack_spell"  a SPELL currently on the stack (Counterspell,
	//                  Negate, Swan Song)
	//   "stack_ability" an activated or triggered ABILITY on the
	//                  stack (Stifle, Strionic Resonator) — #1211
	//   "stack_item"   either (Disallow, Voidslime, Deflecting Swat,
	//                  Bolt Bend, Tale's End) — #1211
	//   "card_in_graveyard" a card in any graveyard (Regrowth, Eternal
	//                       Witness)
	//
	// Target count is always 1 in S14; multi-target (Arcing Lightning
	// style "distribute 3 damage") is S22 territory.
	//
	// S20: prefer Targets. When Targets is set, TargetMode is derived
	// from Targets.Mode and this field is ignored. Cards still on a
	// bare TargetMode get the S13.1 free-form picker with no
	// server-side legality check.
	TargetMode string

	// Targets is the S20 structured targeting clause: which zones and
	// players the single target slot accepts, and the predicate a
	// candidate must pass. Drives the client's legal-target set, the
	// announce-time check (CR 601.2c) and the resolution re-check
	// (CR 608.2b). Build it with the constructors in targets.go —
	// TargetAny(), TargetCreature("target non-black creature",
	// NonBlack()), TargetSpell(…), TargetCardInGraveyard(…). Nil
	// means no structured targeting.
	Targets *game.TargetSpec

	// ReturnedAura is the enchant clause of the card's Aura form, for a
	// creature that "returns to the battlefield. It's an Aura enchantment
	// with enchant Forest you control …" (Harold and Bob, First Numens;
	// ADR 0154's 2026-10-23 amendment): EnchantLand(Subtype("Forest"),
	// YouControl()). Not Targets, which a creature spell would read as its
	// own cast-time target. Read only for a permanent whose
	// game.Card.ReturnedAura is set, by the CR 303.4f host choice as it
	// enters and by the CR 704.5m legality check afterwards. A card that
	// sets it carries ReturnedAuraForm's statics and returns itself with
	// WhenThisDiesReturnItAsAnAura.
	ReturnedAura *game.TargetSpec

	// AttachOnlyTo is an Equipment's "<this> can be attached only to
	// <a quality>" (Konda's Banner, #5846): AttachedOnlyTo("a legendary
	// creature", Legendary()). The engine holds every attach of the
	// permanent to it (CR 301.5b, CR 701.3b: an equip or an effect aimed
	// elsewhere doesn't move it) and unattaches it from a host that stops
	// meeting it (CR 301.5c, CR 704.5n). The equip ability is left as
	// printed: "Equip {2}" still targets any creature you control, and on
	// one this rejects it resolves and does nothing (Gate Smasher's and
	// O-Naginata's rulings). Nil for every other card.
	AttachOnlyTo *game.TargetSpec

	// ManaAbilities is the list of activated mana abilities the card
	// exposes from the battlefield. Each entry is one tap-or-cost-
	// for-mana ability — Sol Ring's "{T}: Add {C}{C}", Birds of
	// Paradise's "{T}: Add one mana of any color", Arcane Signet's
	// commander-identity-restricted variant
	// (NarrowToCommanderIdentity). Mana abilities do NOT use the stack
	// (CR 605.3); they resolve synchronously when the
	// activate_mana_ability action fires. The Index a client sends in
	// the action payload is the position in this slice.
	//
	// Empty / nil for cards that have no mana abilities (the vast
	// majority of S15 catalog). Basic lands get a synthetic default
	// ability derived from their TypeLine when no catalog entry
	// declares ManaAbilities — see Game.ActivateManaAbility for the
	// fallback shape.
	//
	// Added in S15 sub-PR 2.
	ManaAbilities []ManaAbility

	// Static is the list of continuous-effect static abilities the
	// card contributes to the layer engine while on the battlefield
	// (CR 613). Each entry declares its `Layer`, `SubLayer` (for
	// Layer7PT only), an `AppliesTo` predicate evaluated per
	// candidate target on every recompute pass, and an `Apply`
	// function that mutates the candidate's `Characteristic` in
	// place. The engine recomputes from scratch on every relevant
	// event (battlefield zone change, counter change) — so AppliesTo
	// re-runs against the current board state every time.
	//
	// Empty / nil for cards with no static abilities (the S15
	// majority). When non-empty, the card's effects only apply
	// while it's on the battlefield (CR 113.6 default — non-
	// battlefield-zone statics are deferred to a later sprint).
	//
	// Reaches directly into `game.StaticAbility` rather than a
	// per-package adapter type because the function shapes already
	// reference `game.Card` / `game.Game` / `game.Characteristic` —
	// no information would survive a parallel struct.
	//
	// Added in S16 sub-PR 3.
	Static []game.StaticAbility

	// Replacements is the list of CR 614 replacement effects the
	// card contributes while on the battlefield. Each entry
	// declares a `Watches` pre-filter (which event kinds it cares
	// about), an `AppliesTo` predicate evaluated per candidate
	// event, a `Replace` function that mutates or cancels the
	// event, and metadata (Controller, SelfReplacement, Label) for
	// the CR 616 order-choose prompt.
	//
	// Empty / nil for cards with no replacement effects (the S16
	// majority). When non-empty, the replacements fire only while
	// the card is on the battlefield (CR 113.6 default).
	//
	// Reaches directly into `game.ReplacementEffect` rather than a
	// per-package adapter type because the function shapes already
	// reference `game.ReplacementEvent` / `game.Game` / `game.Card` —
	// parallels the S16 `Static []game.StaticAbility` pattern.
	//
	// Added in S17 sub-PR 2. Populated by catalog cards starting
	// in sub-PR 3 (Doubling Season, Hardened Scales, Branching
	// Evolution).
	Replacements []game.ReplacementEffect

	// EntersWithCountersFromCast is the card's printed "this permanent
	// enters with N counters on it" where N is read from the SPELL
	// that became it (CR 614.1c, #1002) — Hangarback Walker's X,
	// Etched Oracle's sunburst. Build each clause with a constructor
	// from entry_counters.go and never by hand:
	//
	//	EntersWithCountersFromCast: []game.EntryCountersFromCast{
	//	    XCounters(game.CounterPlusOne),
	//	},
	//
	// It is NOT the slot for "enters with three +1/+1 counters" or
	// "enters with a counter for each Zombie card in your graveyard".
	// Those read the board, not the announcement, and stay ordinary
	// self-replacements in Replacements — b10EntersWithCounters and
	// b19EntersWithCountersCounted. This slot exists only because the
	// announcement is the one thing a replacement cannot reach on its
	// own: the engine seeds it onto the entry event from the resolving
	// StackItem (game/entry_counters.go).
	//
	// A permanent that did not come from a spell — reanimated, put
	// onto the battlefield, a token — declares nothing and enters with
	// none (CR 107.3b).
	EntersWithCountersFromCast []game.EntryCountersFromCast

	// PrintedKeywords is the list of combat keywords printed on the
	// card — entries like "flying", "reach", "deathtouch", "lifelink",
	// "trample", "vigilance", "first strike", "double strike",
	// "menace", "defender", "haste", "flash". Canonical lowercase
	// tokens; see docs/adding-cards.md "Adding a combat-keyword card" for the
	// complete table.
	//
	// Feeds two consumers:
	//
	//   1. On-battlefield: the entries are the object's own
	//      characteristics, so they are in the baseline the layer pass
	//      starts from (game.printedInputs). They are not a static: a
	//      removal of any timestamp, "loses flying" included, takes
	//      them away, and a grant of a later one gives them back
	//      (CR 613.7, #4236). The keyword lands in
	//      `card.Effective().Abilities` alongside grants from other
	//      cards' static abilities (Lord of Atlantis).
	//   2. Off-battlefield: game.HasKeyword (keywords.go) falls back
	//      to `CatalogPrintedKeywords(oracleID)` when the card has
	//      no `effective` cache — needed for flash gating on a
	//      card still in hand.
	//
	// Keyword behaviour itself is engine-side (flying block
	// restriction, trample overflow, etc.); card files just declare
	// the strings.
	//
	// Empty / nil for cards with no printed combat keywords (the
	// S17 majority). Added in S18 sub-PR 2.
	PrintedKeywords []string

	// PrintedColorless is the printed characteristic-defining ability
	// "<this> is colorless." (Ghostfire, CR 604.3): the card is colourless
	// in every zone whatever its mana cost, as a devoid card is
	// (game/devoid.go). Not a keyword, so it shows no badge.
	PrintedColorless bool

	// TeachCost is "Teach {cost}" (game.CardDef.TeachCost, game/teach.go):
	// the spell is exiled taught to a creature its controller controls as
	// it resolves, and that creature can copy it and cast the copy for this
	// cost.
	TeachCost string

	// Triggered is the list of CR 603 triggered abilities the card
	// declares for the S19 auto-fire dispatcher. Each entry watches a
	// set of EventKinds, predicates whether a specific event triggers
	// the source, and builds the StackItem to enqueue onto
	// g.PendingTriggers — same queue the manual S13.1
	// AnnounceTrigger feeds. The harvester (game.triggerHarvester)
	// walks the battlefield + LKI map on every event emit and runs
	// each declared TriggeredAbility's Watches → AppliesTo → Build
	// pipeline.
	//
	// Empty / nil for cards with no auto-fire triggers (the S18
	// majority). Sub-PR 1 ships the dispatcher framework with zero
	// catalog declarations — sub-PRs 3-7 fill in cards. Manual
	// AnnounceTrigger remains for non-catalog cards and "hidden info"
	// triggers (cards in hand with cast-replacement triggers).
	//
	// Reaches directly into `game.TriggeredAbility` rather than a
	// per-package adapter type — same rationale as Static and
	// Replacements.
	//
	// Added in S19 sub-PR 1.
	Triggered []game.TriggeredAbility

	// AugmentTrigger and AugmentText are an augment card's incomplete
	// triggered ability (S7-09, game/augment.go): declare both with
	// AugmentWhen. Nil and empty on every other card.
	AugmentTrigger func(host game.TriggeredAbility, label string) game.TriggeredAbility
	AugmentText    string

	// AugmentActivated is an augment card whose incomplete ability is an
	// activated one, a cost and a colon (S8-24, game/augment.go): declare
	// its Cost (and SorcerySpeed when printed) here and the printed
	// "{cost}:" in AugmentText; leave Effect, Targets and Label empty —
	// the host's row supplies them. Nil on every other card.
	AugmentActivated *ActivatedAbility

	// ManaTriggers are the CR 605.1b TRIGGERED MANA abilities: a
	// trigger that fires when a permanent is TAPPED FOR MANA, adds
	// mana, and therefore does not use the stack at all (CR 605.4a).
	// "Whenever enchanted land is tapped for mana, its controller adds
	// an additional {G}" — Wild Growth, Overgrowth, Utopia Sprawl,
	// Fertile Ground, Mana Flare, Mirari's Wake.
	//
	// NOT Triggered, and the test is one line: if the ability adds
	// mana off a mana ability and does not target, it belongs here. A
	// Triggered entry would go on the stack and give both players a
	// priority window before the mana arrived, which is exactly what
	// CR 605.4a forbids — and by then the spell it was meant to pay
	// for has already been paid for. An "add mana" trigger that fires
	// on a CAST or an ATTACK is an ordinary stack trigger (CR 605.5a)
	// and stays in Triggered.
	//
	// Build them with the constructors in mana_triggers.go
	// (WheneverEnchantedLandTapsForMana and friends). See
	// [ADR 0074](../../../../docs/decisions/0074-triggered-mana-abilities.md)
	// and docs/adding-cards.md. Added by #763.
	ManaTriggers []game.ManaTrigger

	// TriggerDoublers are CR 603.2d effects that add one instance to
	// a matching triggered ability when it is harvested. The game
	// package owns the query and applies the predicates at trigger
	// time; the catalog only declares the card's printed condition.
	TriggerDoublers []game.TriggerDoubler

	// TriggerSuppressors are the statics that say an event "doesn't
	// cause abilities to trigger" (CR 603.2): Torpor Orb, Hushbringer,
	// Elesh Norn, Mother of Machines. They are the doubler's sibling,
	// asked first at the same harvest point, and a suppressed ability
	// is never queued, prompted or doubled. Build them with
	// SuppressesEntering / SuppressesDying / OfOpponentsPermanents in
	// trigger_suppression.go. #1735.
	TriggerSuppressors []game.TriggerSuppressor

	// PrintedAbilityRows groups the card's rows into its printed
	// non-keyword abilities, one entry per paragraph in printed order
	// (game.PrintedAbilityRows, S82 GAP12). Declare it only for a card
	// whose grouping game.PrintedAbilitiesOf cannot derive from its text
	// ("one of its abilities", The Whiteboarder).
	PrintedAbilityRows []game.PrintedAbilityRows

	// Modes is the S20 sub-PR 4 modal-spell clause ("Choose one —").
	// Each option carries its oracle bullet and, when the bullet
	// targets, its own TargetSpec; the engine derives the cast's
	// effective target clause from the chosen options and the client
	// shows a mode picker before targeting. OnResolve reads the
	// choice back with ctx.HasMode(i). Build it with ChooseOne /
	// ChooseN in modes.go. Nil for non-modal cards.
	//
	// Sub-PR 4 limit: at most one chosen option may target, so a
	// "choose two" card may carry targets on at most one option
	// (Register panics otherwise). Per-mode target slots are the
	// deferred multi-target work.
	Modes *game.ModeSpec

	// AdditionalCost is the S21 sub-PR 5 "As an additional cost to
	// cast this spell, …" clause (CR 601.2f). Only the discard shape
	// exists today: Thrill of Possibility, Big Score, Unexpected
	// Windfall. The caster picks the cards in a client prompt that
	// opens BEFORE targeting, matching the order costs are paid in,
	// and the engine pays the cost with the spell already on the
	// stack so discard payoffs (Mary Read and Anne Bonny, Marauding
	// Mako) trigger above it. Build it with DiscardCost(n). Nil for
	// cards with no additional cost.
	//
	// ADR 0100 §2: an either/or cost ("sacrifice an artifact or discard
	// a card") is EitherCost over keyed branches, in this same slot —
	// the caster announces which branch on cast_spell's cost_branch.
	//
	// ADR 0100 §3: a variable sacrifice — SacrificeXCost ("sacrifice X
	// lands") or SacrificeAnyNumberCost ("(you may) sacrifice any number
	// of creatures") — lives only in this slot, and a plan that holds
	// one holds no other sacrifice.
	AdditionalCost *game.AdditionalCost

	// OptionalCosts are the additional costs the caster may CHOOSE to
	// pay while announcing the spell (CR 601.2b) — kicker
	// (CR 702.33), multikicker (CR 702.33d), buyback (CR 702.27).
	// ADR 0073.
	//
	//	OptionalCosts: []game.AdditionalCost{Kicker("{4}")},                       // Burst Lightning
	//	OptionalCosts: []game.AdditionalCost{Multikicker("{G}")},                  // Wolfbriar Elemental
	//	OptionalCosts: []game.AdditionalCost{Buyback("{3}")},                      // Capsize
	//	OptionalCosts: []game.AdditionalCost{BuybackSacrifice("a land", MatchLand)}, // Constant Mists
	//	OptionalCosts: []game.AdditionalCost{KickerSacrifice("a creature", Creature())}, // Gatekeeper of Malakir
	//
	// A SEPARATE slot from AdditionalCost, not a widening of it,
	// because an optional cost has an INDEX: the announcement names
	// positions in this slice, and so does the record the engine
	// keeps of what was paid. Register cross-checks the two slots, so
	// an entry here without Optional set — or an Optional cost in the
	// mandatory slot — fails at boot rather than silently.
	//
	// Build the entries with the keyword constructors in
	// additional_cost.go, never by hand: each one carries the Key the
	// engine reads (ctx.WasKicked, and buyback's return-to-hand
	// route), and a hand-rolled game.AdditionalCost{Optional: true}
	// compiles and does nothing.
	//
	// OnResolve reads the choice back with ctx.WasKicked() /
	// ctx.KickedTimes(), or ctx.OptionalCostTimes(key) for a cost
	// with another name. A permanent's own "when this enters, if it
	// was kicked" trigger reads game.CardKickedTimes(*source).
	OptionalCosts []game.AdditionalCost

	// Gift is the card's "Gift a [something]" (CR 702.174, ADR 0089),
	// built with GiftACard / GiftAFood / GiftATappedFish /
	// GiftATreasure, plus .Instead(clause) when a promised gift swaps
	// the target clause:
	//
	//	Gift: GiftACard(),                                     // Dawn's Truce
	//	Gift: GiftACard().Instead(TargetSpell("target spell")), // Long River's Pull
	//
	// ONE declaration, and buildDef grows everything from it: the
	// optional cost the caster pays by choosing an opponent (appended
	// after OptionalCosts, so a kicker keeps its index), the gift
	// itself BEFORE OnResolve on an instant or sorcery (CR 702.174j),
	// and the "when this enters, if the gift was promised" trigger on a
	// permanent (CR 702.174b). Do not also declare a gift cost in
	// OptionalCosts — Register refuses it.
	//
	// The card's own "if the gift was promised" branches read
	// ctx.GiftPromised() in OnResolve, or source.GiftPromised() from a
	// permanent's own trigger.
	Gift *Gift

	// CantBeCountered is the S23 "This spell can't be countered"
	// rider (Supreme Verdict). A spell that declares it is still a
	// legal target for Counterspell — the counter resolves and does
	// nothing (CR 701.6a), which is a different and observable thing
	// from the counterspell fizzling.
	//
	// Only a card's OWN printed rider belongs here. A permanent's
	// "<these> spells you control can't be countered" is
	// SpellsCantBeCountered below, and mana that says so (Cavern of
	// Souls) is a spend rider; see
	// server/internal/game/cant_be_countered.go.
	CantBeCountered bool

	// CantBeCopied is the spell's printed "This spell can't be copied"
	// (See Double). Every spell-copy door (Twincast, storm, Casualty,
	// Chef's Kiss) makes no copy of a spell that carries it, and does so
	// before the CR 707.10c "choose new targets" prompt opens, so
	// nobody is asked to retarget a copy that will not exist.
	CantBeCopied bool

	// FlashWithCleanupSacrifice is the Visions-era rider "You may cast
	// this spell as though it had flash. If you cast it any time a
	// sorcery couldn't have been cast, the controller of the permanent
	// it becomes sacrifices it at the beginning of the next cleanup
	// step" (Necromancy, #3156). The engine opens the instant-speed
	// window for the card and remembers on the spell whether the cast
	// needed this permission; see game/flash_cleanup_sacrifice.go.
	FlashWithCleanupSacrifice bool

	// FlashIf is "You may cast this spell as though it had flash if
	// <condition>" (#5207): a timing permission, not an alternative cost,
	// so the flash cast still takes any cost the caster picks (CR 118.9a
	// limits alternative costs, not timing). Build it with FlashIfYou /
	// FlashIfXAtMost / FlashIfTargets; a condition on paying a cost ("if
	// you pay {2} more", "if you behold a Dragon") is an optional cost
	// instead (FlashForMore, OptionalBeholdOpeningFlash). See
	// game/flash_if.go.
	FlashIf *game.FlashIf

	// CastTimeValues are the numbers this spell fixes AS IT IS CAST
	// (CR 601.2i, #3781): Lifestream's Blessing's "X is the greatest
	// power among creatures you controlled as you cast this spell". The
	// engine stamps them on the stack item after every cost is paid and
	// before anyone can respond; OnResolve reads one back with
	// ctx.CastValue(key), unchanged by whatever happened in response.
	// A card that reads the board at RESOLUTION does not belong here.
	CastTimeValues []game.CastTimeValue

	// ChoosesCreatureTypeAsCast is "<target creatures> of the creature
	// type of your choice" (Selective Snare, #6245): the caster names a
	// creature type as they cast the spell (CR 601.2c), stamped on the
	// spell as its chosen type, which OfTheChosenType target clauses read
	// at announce and again at resolution (CR 608.2b).
	ChoosesCreatureTypeAsCast bool

	// CantBeCounteredIf is the CONDITIONAL "this spell can't be
	// countered": "If X is 5 or more, this spell can't be countered"
	// (Banefire), "Hellbent — If you have no cards in hand, this spell
	// can't be countered" (Demonfire). The condition is judged when
	// something tries to counter the spell, through the same gate as
	// CantBeCountered. Nil is never.
	CantBeCounteredIf game.SpellCondition

	// SpellDamageCantBePrevented is the spell's own "the damage can't
	// be prevented" (CR 615.12, ADR 0107 §5) under its condition —
	// Always() for Combust and Pinpoint Avalanche, X of 5 or more for
	// Banefire. Judged as the spell deals its damage; the stack chip
	// reads the same answer. Nil is never. An ABILITY's "the damage
	// can't be prevented", or one that depends on the target (Lava
	// Burst's "to a creature"), is DealDamage.CantBePrevented instead.
	SpellDamageCantBePrevented game.SpellCondition

	// SpellsCantBeCountered are this permanent's printed "<these>
	// spells can't be countered" statics (ADR 0106 §4, #1806). Build
	// them with the constructors in counter_shields.go, whose name
	// says whose spells:
	//
	//	SpellsCantBeCountered: []game.CounterShieldStatic{
	//		SpellsYouControlCantBeCountered("Spells you control can't be countered."), // Chimil
	//		SpellsYouCastCantBeCountered("…", ManaValueGE(5)),                          // Thryx
	//		AnyPlayersSpellsCantBeCountered("Creature spells can't be countered.", Creature()), // Gaea's Herald
	//	},
	//
	// NOT a layer effect: "can't be countered" modifies the rules of
	// the game (CR 613.11), so the counter gate reads these live off
	// the battlefield, keyed by CatalogAbilityKey, every time a spell
	// would be countered. Nil for nearly every card.
	SpellsCantBeCountered []game.CounterShieldStatic

	// AlternativeCosts is the S22 "you may cast this spell for its
	// overload / evoke / cleave cost" clause (CR 118.9) — a cost paid
	// INSTEAD of the mana cost, not alongside it like AdditionalCost.
	// Build the entries with Overload / Evoke / Cleave in
	// alternative_cost.go, never by hand: each keyword bundles a
	// text rewrite with its price, and the rewrite is the half a
	// card file would forget.
	//
	//	AlternativeCosts: []game.AlternativeCost{Overload("{4}{R}")},
	//
	// A slice because a card can offer more than one (spree, the
	// modal-cost cards). Nil for nearly every card. OnResolve reads
	// the choice back with ctx.PaidAltCost("overload").
	AlternativeCosts []game.AlternativeCost

	// CastCondition is "you may cast this spell only if …" — CR
	// 205.4e's legendary sorcery ("only if you control a legendary
	// creature or planeswalker"), and the "cast only if" family
	// generally. Checked once, at announce, by the one cast gate
	// (ADR 0073 §7), and never at resolution: a condition that
	// stopped holding while the spell was on the stack does not
	// counter it.
	//
	//	CastCondition:      LegendarySorcery(),                    // Urza's Ruinous Blast
	//	CastConditionLabel: LegendarySorceryLabel,
	//
	// CastConditionLabel is the clause as printed and is REQUIRED
	// with it: the refusal carries the label to the client, and a
	// condition with no label produces a toast that says nothing.
	// Register panics on either without the other.
	//
	// Contract, the same one an ability's Condition has: read-only,
	// runs under g.mu (use *ForEffect accessors), and reads only
	// public information, because the answer reaches every viewer as
	// `cant_cast` on the card.
	CastCondition      func(g *game.Game, controller uuid.UUID, card game.Card) bool
	CastConditionLabel string

	// CastRestrictions are the "can't cast" statics this PERMANENT
	// imposes (CR 101.2) — Rule of Law's "each player can't cast more
	// than one spell each turn", Grafdigger's Cage's "players can't
	// cast spells from graveyards or libraries", Rakdos, Lord of
	// Riots' "you can't cast creature spells unless an opponent lost
	// life this turn".
	//
	// Read from the BATTLEFIELD through CatalogAbilityKey, like a
	// cost modifier and for the same reasons: a permanent that has
	// lost its abilities stops restricting, one whose designation
	// gate is unsatisfied is not there at all, and nothing is stored
	// so the source leaving lifts the restriction on the next query.
	// Build with the constructors in cast_restriction.go.
	CastRestrictions []game.CastRestriction

	// LandPlayRestrictions are the "can't play lands" statics this
	// PERMANENT imposes (ADR 0109 §4, #1895; CR 101.2, 305.1) —
	// Territorial Dispute's "players can't play lands", Aggressive
	// Mining's "you can't play lands", City in a Bottle's "players
	// can't … play lands with a name originally printed in Arabian
	// Nights". A land play is not a cast, so a CastRestriction does not
	// reach one; this slot is its twin.
	//
	// Read from the BATTLEFIELD through CatalogAbilityKey, like a cast
	// restriction: a permanent that has lost its abilities stops
	// restricting and nothing is stored, so the source leaving lifts the
	// ban on the next query. The same function (Game.LandPlayGateLocked)
	// is asked by the play itself, the legal-move enumerator and the
	// view, so a land it refuses is never offered. A "this turn" ban
	// from a resolved spell is not this slot: use
	// CantPlayLandsThisTurn. Build with the constructors in
	// land_play_restriction.go.
	LandPlayRestrictions []game.LandPlayRestriction

	// TurnFaceUpRestrictions are the "can't be turned face up" statics
	// this permanent imposes while it is on the battlefield (#5241):
	// Karlov Watchdog's "Permanents your opponents control can't be
	// turned face up during your turn". Read live from the battlefield
	// through CatalogAbilityKey, like LandPlayRestrictions, by the
	// turn-face-up special action's window (so the engine, the
	// enumerator and the view agree) and by game.TurnFaceUpForEffect.
	TurnFaceUpRestrictions []game.TurnFaceUpRestriction

	// IgnorableEffect declares that the player a static ability bears on
	// may ignore it until end of turn by sacrificing a permanent (CR
	// 116.2d, #1986) — Damping Engine's last sentence. The restrictions
	// that ARE that ability (the CastRestrictions and LandPlayRestrictions
	// above) carry Ignorable: true; Register refuses one without the
	// other, so a card cannot offer an ignore that switches nothing off.
	IgnorableEffect *game.IgnorableEffect

	// EntryRestrictions are the "can't enter the battlefield" statics
	// this PERMANENT imposes (#1985; CR 101.2, 305.4) — Worms of the
	// Earth's "Lands can't enter the battlefield", Grafdigger's Cage's
	// "Creature cards in graveyards and libraries can't enter the
	// battlefield". A prohibition on the zone change itself, however
	// the object gets there: a land play, a resolving permanent spell, a
	// search, a reanimation, a flicker's return, a hand put, a created
	// token. Not a replacement effect, and not a LandPlayRestriction
	// (putting a land onto the battlefield is not playing it), though a
	// land that can't enter can't be played either and the land-play
	// gate says so.
	//
	// Read from the BATTLEFIELD through CatalogAbilityKey: a permanent
	// that has lost its abilities stops restricting. A refused object
	// stays where it was; a refused permanent spell goes to its owner's
	// graveyard (CR 608.3e); a refused token is never created. Build
	// with the constructors in entry_restriction.go.
	EntryRestrictions []game.EntryRestriction

	// TargetingRestrictions are the "<these> can't be the targets of
	// spells or abilities" statics this PERMANENT imposes on a whole
	// ZONE (ADR 0109 §6, #1885; CR 601.2c, 608.2b, 101.2) — Ground
	// Seal's "Cards in graveyards can't be the targets of spells or
	// abilities", Tomik's "Lands on the battlefield and land cards in
	// graveyards can't be the targets of spells or abilities your
	// opponents control". Not the object's own shroud or hexproof, which
	// are keywords: a rule about a zone is a static of some other
	// permanent.
	//
	// Read from the BATTLEFIELD through CatalogAbilityKey, live, at the
	// two targeting choke points (the legal-target walk the view and the
	// enumerator read, and the announce and resolution checks), so a
	// card it refuses is never offered, a spell aimed at one can't be
	// cast, and one already aimed at one fizzles. A cost or a "choose"
	// that is not "target" is not refused. Build with the constructors
	// in targeting_restriction.go.
	TargetingRestrictions []game.TargetingRestriction

	// ActivationRestrictions are the "can't be activated" statics
	// this PERMANENT imposes on other objects' activated abilities
	// (CR 602.5) — Cursed Totem's "activated abilities of creatures
	// can't be activated", Linvala's "…of creatures your opponents
	// control…", Collector Ouphe's "…of artifacts…", Pithing
	// Needle's "…of sources with the chosen name … unless they're
	// mana abilities".
	//
	// Read from the BATTLEFIELD through CatalogAbilityKey, like a
	// cast restriction and for the same reasons: a permanent that
	// has lost its abilities stops restricting, one whose
	// designation gate is unsatisfied is not there at all, and
	// nothing is stored so the source leaving lifts the restriction
	// on the next query. Build with the constructors in
	// activation_restriction.go. #1210, ADR 0073's amendment of
	// 2026-09-22.
	ActivationRestrictions []game.ActivationRestriction

	// ActivationTimings declares the per-player activation-TIMING
	// statements this PERMANENT makes while it is on the battlefield
	// (#1208, ADR 0066's and ADR 0073's amendments of 2026-09-23) —
	// The Wandering Emperor's "as long as she entered this turn, you
	// may activate her loyalty abilities any time you could cast an
	// instant", Teferi, Master of Time's clause without the
	// condition, Leonin Shikari's "you may activate equip abilities
	// any time you could cast an instant".
	//
	// The ACTIVATION twin of CastTimings, and it has only this one
	// home: every card that prints such a statement is a permanent
	// that says it for as long as it is there, so nothing is stored
	// and the window is the source's presence — the same argument
	// CastPermissions and CastTimings make, with no second half.
	//
	// Read from the BATTLEFIELD through CatalogAbilityKey, so a
	// permanent that has lost its abilities stops saying it and one
	// whose designation gate is unsatisfied is not there at all.
	// Build with the constructors in activation_timing.go rather
	// than by hand: they carry the printed label and the predicate,
	// which are the two halves a card file gets wrong.
	ActivationTimings []game.ActivationTiming

	// TapCost is the S22 "tap permanents you control to help pay"
	// cost component — convoke (CR 702.51) and waterbend, which are
	// the same mechanic under two names. Unlike the other cost slots
	// this one does not add a demand, it SPENDS against one: each
	// permanent tapped pays for {1}, or (convoke only) for one mana
	// of that permanent's colour.
	//
	// Build it with Convoke() or Waterbend("{X}") in tap_cost.go,
	// never by hand: the keyword carries the pool of legal permanents
	// and the colour rule with it, and a card file that got the
	// colour rule wrong would ship a card stronger than printed.
	//
	//	TapCost: Convoke(),
	//	TapCost: Waterbend("{X}"),
	//
	// Nil for nearly every card. The caster's picks ride cast_spell
	// as `tap_ids`; tapping nothing is always legal.
	TapCost *game.TapPermanentsCost

	// Delve is CR 702.66: "For each generic mana in this spell's total
	// cost, you may exile a card from your graveyard rather than pay
	// that mana." It is not an additional or an alternative cost
	// (CR 702.66b) — it is a way of PAYING the total, priced next to
	// convoke (ADR 0100 §1) — so it is a bit and nothing else:
	//
	//	Delve: true, // Treasure Cruise
	//
	// The caster's picks ride cast_spell as `delve_ids`; exiling
	// nothing is always legal. The engine does the rest: the budget
	// (CastPrice.DelveBudget), the exile at CR 601.2h, and the record
	// of what was exiled (PaidCost.Delved, CR 607.2q). A card that
	// reads the cards "exiled with it" reads them off the permanent
	// (ADR 0100 sub-PR 2): CountersPerDelved for "enters with a counter
	// for each … card exiled with it" (Murktide Regent), and
	// game.Card.Delved resolved through Game.DelvedCardsForEffect for a
	// static or a trigger (Soulflayer, Ethereal Forager).
	Delve bool

	// CantSpendMana is "You can't spend mana to cast this spell"
	// (Hogaak, Arisen Necropolis; #6227, CR 106.1, CR 601.2h). Like
	// Delve it adds no demand to the cost — it is a rule about the
	// PAYMENT — so it is a bit and nothing else:
	//
	//	CantSpendMana: true, // Hogaak, Arisen Necropolis
	//
	// The engine does the rest: the mana half of the total cost has to
	// be covered by the convoke taps (TapCost) and the delve exiles
	// (Delve) the announcement makes, no mana in the pool may pay any
	// of it, the auto-tapper plans nothing for it, the legal-move list
	// offers no cast it could not pay that way, and a cast that leaves
	// anything owed is refused for insufficient mana.
	//
	// Declare it only beside a TapCost or Delve: on its own it is a
	// card nothing could ever cast, which is a card file's mistake and
	// not a printed card (CheckCantSpendMana refuses it at boot).
	CantSpendMana bool

	// Splice is CR 702.47's "Splice onto [quality] [cost]" (#1989, ADR
	// 0202). Declare it with SpliceOntoArcane / SpliceOntoInstantOrSorcery
	// and write the rest of the card as usual: its Targets and OnResolve
	// ARE the rules text a spell gains when the card is spliced onto it.
	//
	//	Splice: SpliceOntoArcane("{2}{R}{R}"), // Overblaze
	//
	// The engine does the rest: the offer while the card is in hand, the
	// cost at CR 601.2f, the reveal, the targets (CR 702.47d) and the
	// text running after the main spell's (CR 702.47b) with the spell as
	// its source (CR 702.47c). Only a mana splice cost is expressed.
	Splice *game.SpliceAbility

	// SpendOnly is the spell's own "Spend only black mana on X" (Drain
	// Life, Consume Spirit) or "Spend only black and/or red mana on X"
	// (Soul Burn) — a restriction on the mana that pays THIS spell
	// (#2556, ADR 0040's 2026-10-07 amendment). Build it with
	// SpellSpendOnlyOnX; never by hand.
	//
	//	SpendOnly: SpellSpendOnlyOnX("B"), // Drain Life
	//
	// The cast pricer stamps it on the price and costAsPaidByLocked
	// folds it for the announced X, so the cast, its auto-tap, the
	// legal-move list and the auto-tap preview all pay it the same way
	// and the price shown stays printed. Refused beside Delve or
	// TapCost (convoke / waterbend), where which part of the cost a
	// tap or an exiled card pays is a question no printed card asks.
	SpendOnly *game.ManaSpendOnly

	// SpendOnlySources is "Spend only mana produced by basic lands to
	// cast this spell" (Imperiosaur) or "…by creatures" (Myr Superion):
	// a restriction on the SOURCE of the mana that pays this spell.
	//
	//	SpendOnlySources: game.ManaSourceBasicLand, // Imperiosaur
	//
	// Carried by the cast's ManaSpendContext, so the pool solver
	// refuses mana from any other source and the auto-tapper plans from
	// qualifying permanents only. Zero for every other card.
	SpendOnlySources game.ManaSourceKinds

	// VariableTargetCounts is a spell whose cost variables after X ({Y},
	// {Z}) are the target counts of its first target clauses, in order:
	// The Ultimate Nightmare of Wizards of the Coast® Customer Service's
	// "X damage to each of Y target creatures and Z target players or
	// planeswalkers" (S82 seam S11-08; game/cost_variables.go).
	// The clauses are "any number" ones (WithCount(0, 0)); each declared
	// target is paid as one generic mana and counts toward the spell's mana
	// value on the stack.
	VariableTargetCounts bool

	// SpellsYouCastHaveDelve is a permanent's "Spells you cast have
	// delve" (Teval, Arbiter of Virtue; ADR 0100 sub-PR 2). A static
	// ability of the permanent (CR 604.1), read off the battlefield as a
	// spell is priced, validated and paid for, so it gives delve to
	// every spell its controller casts while it is there, and to none
	// once it has gone or lost its abilities:
	//
	//	SpellsYouCastHaveDelve: true, // Teval, Arbiter of Virtue
	SpellsYouCastHaveDelve bool

	// FirstSpellHasAssist is a permanent's "The first spell you cast during
	// each of your turns has assist" (Yume, Chronicler of Valor): a static
	// ability of the permanent (CR 604.1), read off the battlefield as a
	// spell is announced (game.SpellHasAssistLocked), so it gives assist to
	// the first spell its controller casts on their own turn while it is
	// there, and to none once it has gone or lost its abilities:
	//
	//	FirstSpellHasAssist: true, // Yume, Chronicler of Valor
	FirstSpellHasAssist bool

	// JumpStartSpellsArentExiled is a permanent's "Spells you cast with
	// jump-start aren't exiled" (Jiffy, Vehicle Repairer; S82 seam S8-09):
	// a static ability of the permanent (CR 604.1), read off the
	// battlefield as a spell its controller cast with jump-start leaves the
	// stack, so the spell goes where it otherwise would (a permanent spell
	// resolves onto the battlefield) instead of into exile (CR 702.133a):
	//
	//	JumpStartSpellsArentExiled: true, // Jiffy, Vehicle Repairer
	JumpStartSpellsArentExiled bool

	// CastableFromLibraryTop is a card's own "As long as this card is the
	// top card of your library, you may look at it any time and you may
	// cast it" (Chittering Illuminator, Pearl Lake Warden; S82 seam S8-09):
	// an ability that functions from the library (CR 113.6b), read off the
	// top card of each library, so its owner sees it and may cast it at its
	// own timing and price while it is there and not once another card is:
	//
	//	CastableFromLibraryTop: true, // Chittering Illuminator
	CastableFromLibraryTop bool

	// AsYouCascadePutALand is "As you cascade, you may put a land card from
	// among the exiled cards onto the battlefield tapped" (Averna, the Chaos
	// Bloom): cascade's land step for this permanent's controller.
	AsYouCascadePutALand bool

	// SplitSecondGrants declares a permanent's "<spells> you control have
	// split second" (CR 702.61; Samut, Tyrant of Naktamun; #3502). A
	// static ability of the permanent (CR 604.1), read LIVE off the
	// battlefield (CR 611.3a): a spell its controller controls has split
	// second for as long as the permanent is there with its abilities,
	// so it stops when the source leaves and starts when one arrives
	// under a spell already on the stack. Not stamped at cast. Build one
	// with InstantAndSorcerySpellsYouControlHaveSplitSecond.
	SplitSecondGrants []game.SplitSecondGrant
	// ActivatesOpponentsArtifacts declares a permanent's "You may activate
	// abilities of artifacts your opponents control as though you control
	// them" (The Fearsome Flock's LEVEL 4+, S11-13). Read live off the
	// battlefield; see game/opponents_artifact_activation.go.
	ActivatesOpponentsArtifacts []game.OpponentsArtifactActivation

	// SplitSecondIfKicked is the spell's own "If this spell was kicked, it has
	// split second" (CR 702.61, CR 702.33; Molten Disaster): the spell has
	// split second from the moment it is on the stack if any kicker was paid
	// for it, an unkicked cast has none. Read once at the cast, with the
	// optional costs the caster chose, so the opponents' responses are refused
	// from the first instant (no cast trigger, which they could answer).
	SplitSecondIfKicked bool

	// PlayersCantCommitCrimes is "Players can't commit crimes" (CR 700.13;
	// Jace's Thuuuuunder Junction): a static of a face-up plane (or any
	// command-zone source) that bars a target choice that would be a crime
	// as a spell is cast, an ability is activated or a triggered ability is
	// put on the stack. Never judged again at resolution.
	PlayersCantCommitCrimes bool
	// CantAttackWithOddNumber is a face-up conspiracy's "You can't attack
	// with an odd number of creatures" (Rule with an Even Hand): the
	// owner's declaration of attackers must be an even number (zero is
	// even), judged as the declaration is finished (CR 508.1c) and in the
	// CR 508.1d requirement reach.
	CantAttackWithOddNumber bool

	// GrantedOptionalCosts are a permanent's "<spells> you cast have
	// <optional cost>" (#3245): Silverquill, the Disputant's casualty 1.
	// Build each with SpellsYouCastHave (casualty.go). Read from the
	// battlefield by game.OptionalCostsForCastLocked.
	//
	//	GrantedOptionalCosts: []game.GrantedOptionalCost{SpellsYouCastHave(
	//	    "Each instant and sorcery spell you cast has casualty 1.", Or(Instant(), Sorcery()), Casualty(1))},
	GrantedOptionalCosts []game.GrantedOptionalCost

	// GrantedTapCosts are a permanent's "<spells> you cast have convoke"
	// (Hoarding Broodlord, Dazzling Theater). Build each with
	// SpellsYouCastHaveConvoke (convoke_grant.go).
	GrantedTapCosts []game.GrantedTapCost

	// CostModifiers is the S28 "spells cost {N} more / {N} less to
	// cast" static (CR 601.2f) the card contributes while it is on
	// the battlefield — Sphere of Resistance, Thalia, Goblin
	// Electromancer, Heartless Summoning, Trinisphere.
	//
	// Deliberately NOT a `Static` entry, for the same reason
	// NoMaxHandSize isn't. The CR 613 layer engine models continuous
	// effects that change a CHARACTERISTIC OF AN OBJECT, and
	// game.StaticAbility's Apply signature is exactly that shape —
	// a *Characteristic and a target *Card. A cost modifier changes
	// neither: it changes what someone PAYS to cast something that
	// is not on the battlefield and has no Characteristic at all.
	// Mana value is explicitly untouched (CR 202.3), so there is
	// no layer for it to sit in.
	//
	// So the engine derives it instead, exactly the way it derives
	// the hand-size answer: the cast path asks the battlefield for
	// every modifier in play and prices the spell through them in
	// CR 601.2f order. Nothing is written anywhere, so nothing has
	// to be unwound when the permanent leaves.
	//
	// Build the entries with CostsMore / CostsLess / CostsAtLeast
	// in cost_modifier.go. Nil for nearly every card.
	CostModifiers []game.CostModifier

	// SelfCostModifiers is "THIS spell costs {N} more / less to cast"
	// (CR 601.2f, 113.6d): Blasphemous Act's "{1} less for each
	// creature on the battlefield", affinity (CR 702.41a), Ghalta's
	// "{X} less where X is the total power of creatures you control",
	// Fireball's "{1} more for each target beyond the first".
	// ADR 0048 addendum §11.
	//
	// The slot, not the constructor, is what makes a modifier apply
	// to its own spell. Write the entries with the same CostsLess /
	// CostsLessEach / CostsMore constructors CostModifiers uses, plus
	// AffinityFor, CostsLessIfItTargets and
	// CostsMorePerTargetBeyondFirst:
	//
	//	SelfCostModifiers: []game.CostModifier{
	//	    AffinityFor("Affinity for artifacts", Artifact()),
	//	},
	//
	// Read only while this card is being priced, from whatever zone it
	// is cast from, for the face being cast; never read from the
	// battlefield. A card can have both slots — Mycosynth Golem has
	// affinity itself and grants it from the battlefield. A CostFloor
	// here panics at Register: no printed card sets a floor on its own
	// cost. Nil for nearly every card.
	SelfCostModifiers []game.CostModifier

	// SetInMotionChoosesOpponent is a scheme's "As you set this scheme in
	// motion, choose an opponent." (game.CardDef.SetInMotionChoosesOpponent,
	// S8-31): the archenemy is asked as the scheme turns face up, and the
	// answer is the scheme's Card.ChosenPlayer.
	SetInMotionChoosesOpponent bool

	// ExhaustPermissions is "you may activate exhaust abilities as
	// though they haven't been activated" (#1184, CR 609.4) — Elvish
	// Refueler, the one printed card that reads the exhaust record and
	// then tells one player to ignore it.
	//
	// Build the entries with MayActivateExhaustAbilitiesAgain in
	// exhaust_permission.go; the predicate is the printed condition
	// and nothing else:
	//
	//	ExhaustPermissions: []game.ExhaustPermission{
	//	    MayActivateExhaustAbilitiesAgain(
	//	        "During your turn, as long as you haven't activated an "+
	//	            "exhaust ability this turn, you may activate exhaust "+
	//	            "abilities as though they haven't been activated.",
	//	        DuringTheControllersTurn(), ControllerHasActivatedNoExhaustAbilityThisTurn()),
	//	},
	//
	// It suspends the GATE and nothing else: the ability still costs
	// what it costs, still checks its Condition, and activating it
	// still writes the record. Read from the battlefield only
	// (CR 113.6). Nil for every other card.
	ExhaustPermissions []game.ExhaustPermission

	// BoastLimits is "creatures you control can boast twice each turn"
	// (CR 702.142, #2697) — Birgi, God of Storytelling. Build the entries
	// with YourCreaturesBoastTimes in boast.go. The printed limit is 1;
	// the largest applicable entry wins. Read from the battlefield only
	// (CR 113.6). Nil for every other card.
	BoastLimits []game.BoastLimit

	// PowerUpExtras is "each power-up ability of permanents you control
	// can be activated an additional time" (CR 702.193, #4571) — Wonder
	// Man, Hollywood Hero. Build the entries with
	// YourPowerUpAbilitiesActivateAnAdditionalTime in power_up.go. Each
	// entry adds to the printed limit of one (two Wonder Men make it
	// three). Read from the battlefield only (CR 113.6). Nil for every
	// other card.
	PowerUpExtras []game.PowerUpExtra

	// AttackTaxes is the CR 508.1h attack tax: "creatures can't attack
	// you unless their controller pays {2} for each creature they
	// control that's attacking you" — Propaganda, Ghostly Prison,
	// Windborn Muse, Sphere of Safety. ADR 0080.
	//
	// A static on the DEFENDER's side, read when the attacking player
	// declares and charged as one announce-time payment on the whole
	// declaration. The "you" is the permanent's own controller and is
	// structural, so a card cannot accidentally tax the table.
	//
	// Build the entries with AttackTax / AttackTaxCounting in
	// attack_tax.go. Nil for nearly every card.
	AttackTaxes []game.AttackTax

	// BlockTaxes is the CR 509.1d block tax: "creatures can't block
	// unless their controller pays {1} for each of those creatures" —
	// Archangel of Tithes' "as long as this creature is attacking"
	// half. ADR 0221. Priced per blocking creature and paid as the
	// defender's block declaration completes. Build the entries with
	// BlockTax / BlockTaxWhileAttacking in block_tax.go. Nil for nearly
	// every card.
	BlockTaxes []game.BlockTax

	// SingleSourceLethalOnly is "This creature can't be destroyed by
	// lethal damage unless lethal damage dealt by a single source is
	// marked on it" (Ogre Enforcer, #6209, CR 704.5g): the one clause
	// that reads WHICH source marked the damage rather than how much is
	// marked. Build it with SingleSourceLethalOnly in
	// single_source_lethal.go. Nil for nearly every card.
	SingleSourceLethalOnly []game.SingleSourceLethalOnly

	// EquipCostAlternatives is "you may pay {0} rather than pay the equip
	// cost of the first equip ability you activate each turn" (Kíli the
	// Resourceful, #4475): a CR 118.9 alternative cost this permanent
	// offers its controller for equip abilities, read from the
	// battlefield. The engine derives a twin row for each equip ability
	// (game/equip_cost_alternative.go). Nil for nearly every card.
	EquipCostAlternatives []game.EquipCostAlternative

	// CyclingCostAlternatives is "you may pay {0} rather than pay cycling
	// costs" (New Perspectives): a CR 118.9 alternative cost this permanent
	// offers its controller for cycling and typecycling abilities, read from
	// the battlefield. The engine derives a twin row for each cycling
	// ability, the equip twin's way, replacing the ability's mana and leaving
	// the rest of its cost (the discard). Nil for nearly every card.
	CyclingCostAlternatives []game.EquipCostAlternative

	// UnearthCostAlternatives is "you may pay {0} rather than pay the
	// unearth cost of the first unearth ability you activate each turn"
	// (Highway Reaver's max speed ability; S82 GAP11 seam S11-03): a CR
	// 118.9 alternative cost this permanent offers its controller for
	// unearth abilities, read from the battlefield. The engine derives a
	// twin row for each unearth ability, the equip twin's way, replacing
	// the whole unearth cost. Nil for nearly every card.
	UnearthCostAlternatives []game.EquipCostAlternative

	// TargetTaxes is a cost a permanent adds to spells that TARGET
	// something: "Spells your opponents cast that target this creature
	// cost an additional 3 life to cast" (Terror of the Peaks, #3860).
	//
	// CR 601.2f's additional costs, charged by a permanent other than
	// the spell and read once the spell's targets are announced (CR
	// 601.2c). The AttackTax family one verb over (ADR 0080): a static of
	// the permanent, collected through the catalog key, gated by a
	// designation in one accessor. CastSpell refuses a caster who can't
	// pay it and charges it with the other additional costs; the
	// legal-move enumerator prices each target set and drops the ones the
	// caster can't afford; the view names each legal target's tax.
	//
	// Build the entries with OpponentsSpellsTargetingThisCostLife in
	// target_tax.go. Nil for nearly every card.
	TargetTaxes []game.TargetTax

	// LifePerTarget is this spell's OWN per-target life surcharge:
	// "This spell costs 3 life more to cast for each target"
	// (Phyrexian Purge, #6206, CR 601.2f).
	//
	// The target tax one owner over: the same cost, keyed on the same
	// thing — what the spell targets, read once the targets are
	// announced (CR 601.2c) and paid with the other additional costs
	// (CR 601.2h) — charged by the spell itself rather than by somebody's
	// permanent. So it joins the same sum, and the cast's CR 119.4
	// refusal, the enumerator's per-target-set pricing, the picker's note
	// beside each candidate and the bot's move cost all read it at once.
	//
	// It counts TARGETS, not targeted permanents, so a clause that
	// targets a player or a spell pays for those too. Build it with
	// CostsLifePerTarget in target_tax.go. The zero value is every other
	// card.
	LifePerTarget game.LifePerTargetCost

	// ImposedSacrifices are the "<spells / activated abilities> cost an
	// additional "Sacrifice a <kind>"" statics of this permanent
	// (Brutal Suppression, #6205, CR 601.2f, 602.2b). Passed to
	// CardDef.ImposedSacrifices; the engine folds them into the object's
	// own sacrifice clause (game/imposed_sacrifice.go). Nil for nearly
	// every card.
	ImposedSacrifices []game.ImposedSacrifice

	// BlockRules are the CR 509.1b block restrictions with a
	// PARAMETER this permanent imposes while it is on the battlefield
	// (ADR 0045 addendum, Decision 11): "can't be blocked except by
	// Walls" (Prowler's Helm), "can't be blocked by creatures with
	// power 2 or less" (Legolas Greenleaf), "creatures with power less
	// than this creature's power can't block creatures you control"
	// (Champion of Lambholt), "can't be blocked by more than one
	// creature" (Vorrac Battlehorns).
	//
	// Build them with the constructors in block_rules.go, never by
	// hand: each one pairs a SCOPE (whose attackers or blockers the
	// rule binds, relative to this permanent) with the rule, and the
	// scope is the part a hand-written closure gets wrong. A flat
	// "can't be blocked" or "can't block" with no parameter is a
	// Restriction bit (RestrictSelf / RestrictAttached), not a rule.
	//
	// Read live at every block check, keyed by CatalogAbilityKey, so a
	// permanent that loses all abilities imposes nothing. Nil for
	// nearly every card.
	BlockRules []game.BlockRule

	// AttackLimits are the CR 508.1c count limits on an attack
	// declaration this permanent imposes while it is on the
	// battlefield: "no more than one creature can attack each combat"
	// (Silent Arbiter, Dueling Grounds), "no more than two creatures
	// can attack you each combat" (Crawlspace). #1507, ADR 0045
	// Decision 44.
	//
	// Build them with NoMoreThanNCanAttackEachCombat /
	// NoMoreThanNCanAttackYouEachCombat in attack_limits.go. The
	// "you" is structural — the limit protects this permanent's
	// controller — so a card file cannot limit attacks on anybody
	// else. The block half of the same printed line ("no more than one
	// creature can block each combat") is a BlockRule, built with
	// NoMoreThanNCanBlockEachCombat. Nil for nearly every card.
	AttackLimits []game.AttackLimit

	// ExertOnAttack is the static ability "You may exert this creature
	// as it attacks" (CR 701.43d, ADR 0130 §2). Build it with
	// ExertAsItAttacks or ExertAsItAttacksUnless in exert.go, and put
	// any linked "when you do" trigger in Triggered with WhenExerted.
	// Nil for nearly every card.
	ExertOnAttack *game.ExertOnAttack

	// HexproofBypasses are this permanent's printed "<these> can be
	// the targets of spells and abilities [you control] as though
	// they didn't have hexproof" statics (CR 702.11, #1560) —
	// Nowhere to Run, Kaya, Bane of the Dead.
	//
	//	HexproofBypasses: []game.HexproofBypass{
	//		AsThoughNoHexproof(BySpellsAndAbilities, And(Creature(), OpponentControls())),
	//	},
	//
	// NOT a layer-6 "loses hexproof" (that is Shadowspear's
	// RemoveKeywordsMod): the creature keeps its hexproof, and the
	// targeting choke point waives it for the sources this names.
	// Read live, keyed by CatalogAbilityKey. Build the entries with
	// the constructors in hexproof_bypass.go. Nil for nearly every
	// card.
	HexproofBypasses []game.HexproofBypass

	// WardSuppressions are this permanent's printed "ward abilities
	// of <these> don't trigger" statics (CR 702.21, #1560) — Nowhere
	// to Run. Build them with WardDoesNotTrigger. Read by the ward
	// trigger itself (WardGranted), so every ward in the catalog
	// honours them. Nil for nearly every card.
	WardSuppressions []game.WardSuppression

	// CastableZones is the S29 "you may cast this card from
	// somewhere other than your hand" declaration (CR 601.2, and
	// every keyword in CR 702 that grants an alternative cast
	// path). Nil — nearly every card — means hand only.
	//
	// The zone is only the PLACE. The PRICE rides
	// AlternativeCost.FromZone, and the two are declared together:
	//
	//	CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
	//	AlternativeCosts: []game.AlternativeCost{Flashback("{2}{R}")},
	//
	// Register panics on a zone-bound cost whose zone is not listed
	// here, because such an offer can never be claimed.
	//
	// Hand is implicit and need not be listed — declaring the
	// graveyard ADDS a path, it never removes the ordinary cast.
	// Listing ZoneCommand is pointless (CR 903.4 grants that one to
	// the format, not the card). ZoneExile is refused (#659) unless
	// CastsItselfFromExile is set; the impulse-exile / airbend /
	// suspend / foretell family grants an exile cast to a single
	// exiled instance instead, through game.CastPermission.
	CastableZones []game.ZoneKind

	// CastsItselfFromExile marks a card whose OWN printed text says
	// "You may cast this card from exile" (Khan, Vengeful Heart), and
	// is the only thing that lets CastableZones list ZoneExile (ADR
	// 0066, amendment of 2026-11-05). Declare both together:
	//
	//	CastableZones:        []game.ZoneKind{game.ZoneExile},
	//	CastsItselfFromExile: true,
	//
	// The engine reads it as a permission for the card's owner while
	// the card is face up in exile, however it got there; a card
	// exiled face down has no text (CR 406.3a) and is not opened.
	// Register panics on either half without the other, and
	// coverage's TestEveryExileCastableCardPrintsTheClause holds the
	// marker to the printed text.
	CastsItselfFromExile bool

	// CastableZonesIf is CastableZones for a zone the card opens only
	// WHILE A CONDITION HOLDS — Lightwheel Enhancements' "Max speed —
	// You may cast this card from your graveyard". Use it, not
	// CastableZones plus a CastCondition, when the clause is the
	// card's permission rather than a restriction on the spell: a
	// CastCondition refuses every cast out of the zone, so a
	// Snapcaster-granted flashback would be refused below max speed,
	// which the printed card never does.
	//
	//	CastableZonesIf: []game.ConditionalCastZone{
	//		MaxSpeedCastableFrom(game.ZoneGraveyard),
	//	},
	//
	// The condition is asked of the card's owner and must be pure
	// (reads the game it is handed, captures nothing). The engine, the
	// view, the legal-move enumerator and the bot all read it through
	// one predicate (game.Game.CardCastableFromAnyFaceLocked), so they
	// cannot disagree. A zone-bound AlternativeCost may name a zone
	// listed here or in CastableZones. Only the graveyard is accepted:
	// hand and command are the format's, exile and the library are
	// per-instance permissions.
	CastableZonesIf []game.ConditionalCastZone

	// CastsOnlyFromGraveyard is "You may cast this card from your graveyard,
	// but not from anywhere else" (Haakon, Stromgald Scourge): the card is
	// refused from every zone but a graveyard, under any permission (the
	// zone half of CR 702.127a's aftermath rule, read through
	// aftermathZoneRule), and its owner's graveyard is open to it. Declare
	// it with no CastableZones entry; Register refuses the pair. Additive.
	CastsOnlyFromGraveyard bool

	// LandPlayPaysManaCost is "You have to pay [its mana cost] to play this
	// land as your land drop" (Glade of the Pump Spells, S82 GAP6): playing
	// the land (CR 305.1) costs its printed mana cost, paid as a spell's
	// cost is (auto-tap, the strict and permissive modes). A land put onto
	// the battlefield any other way costs nothing. Additive.
	LandPlayPaysManaCost bool

	// LandCommander is "<this land> can be your commander" printed on a
	// land (The Magical City, New; S82 GAP9, owner answer Q24 a). The deck
	// checker reads the clause from the Oracle text; in the game, the land
	// as a commander may be played from the command zone as the turn's land
	// play, paying its commander tax in generic mana (CR 903.8's {2} per
	// previous cast or play from there), and it returns to the command zone
	// as any commander does. Additive.
	LandCommander bool

	// CastWhileSearchingLibrary is "While you're searching your library, you
	// may cast this card from your library." (Panglacial Wurm, CR 701.23a,
	// 608.2g, #6216): while its owner has an open search of their own library
	// inside a resolution the card may be cast from the library, ignoring its
	// type's timing (game/search_cast.go). Additive.
	CastWhileSearchingLibrary bool

	// SearchAdmitsSelf is "As you search your library for one or more
	// cards, you may choose <this card> as one of those cards." (Omnipresent
	// Impostor, S11-14): every search of its owner's own library offers the
	// card whatever quality the search states (game/all_card_names.go).
	// Additive.
	SearchAdmitsSelf bool

	// CantSpendManaToCast is "You can't spend mana to cast this spell"
	// (Hogaak, Arisen Necropolis): the cast is refused, in every mode, while
	// any mana remains in its total cost after convoke and delve, and the
	// spell's price is the empty cost, so the pool is never charged. Additive.
	CantSpendManaToCast bool

	// CantBecomeNight is the printed "It can't become night" (Angel of
	// Eternal Dawn): while this permanent is on the battlefield the game
	// does not become night.
	CantBecomeNight bool

	// BedtimeStory is the Saga keyword "Bedtime story" (Night of the Flying
	// Merfolk): the Saga gets no lore counter as it enters, and its
	// controller puts its lore counter on it at the beginning of their end
	// step rather than their precombat main phase. Additive.
	BedtimeStory bool

	// SpecialActions are the CR 116.2 special actions this card
	// offers from its owner's hand — foretell (CR 702.143) and
	// suspend (CR 702.62). A special action does NOT use the stack
	// and is not an ability, which is why it is its own slot rather
	// than an entry in Activated or an AlternativeCost.
	//
	// Declare them with the keyword constructors, never by hand:
	//
	//	SpecialActions: []game.SpecialAction{Foretell("{1}{U}")},
	//	SpecialActions: []game.SpecialAction{Suspend(1, "{R}")},
	//
	// Register refuses a kind the engine cannot carry out, and a
	// suspend declaring no time counters, at boot.
	SpecialActions []game.SpecialAction

	// SpecialActionGrants are special actions this PERMANENT gives to
	// OTHER cards, which SpecialActions above cannot say because it
	// describes only the card's own keywords (#1391). One constructor
	// per printed clause, never a hand-built struct:
	//
	//	SpecialActionGrants: []game.SpecialActionGrant{PlotFromTopOfLibrary()}, // Fblthp, Lost on the Range
	//
	// Register refuses at boot a grant whose kind or zone the engine
	// cannot carry out (game.SpecialActionGrantBuilt).
	SpecialActionGrants []game.SpecialActionGrant

	// ChooseOneOrMoreModes is Far Out's rule (S10-10, game/far_out.go):
	// while this permanent is on the battlefield, its controller may
	// choose one or more different modes for the spells and abilities they
	// control, rather than the indicated number.
	ChooseOneOrMoreModes bool

	// Madness is the card's madness cost (CR 702.35), as printed:
	//
	//	Madness: "{R}",   // Fiery Temper
	//	Madness: "{B}",   // Big Game Hunter
	//	Madness: "{0}",   // Basking Rootwalla — a real free cost
	//
	// One string, because that is the only thing a madness card says
	// that another madness card does not. Both halves of the keyword
	// — the CR 702.35a discard replacement and the exile-zone trigger
	// that offers the cast — are grown from this by buildDef
	// (game.MadnessReplacement, game.MadnessTrigger), so no card file
	// writes either and none can forget one. Register refuses an
	// unparseable cost at boot.
	//
	// Empty — every card but a handful — means the card has no
	// madness.
	Madness string

	// MadnessLife is the "Pay N life" a madness cost adds to its mana
	// (CR 702.35a, 119.4): Shadowgrange Archfiend's "Madness—{2}{B},
	// Pay 8 life" is `Madness: "{2}{B}", MadnessLife: 8`. The offer
	// charges both, and a player with less life than that cannot cast
	// it for its madness cost. Zero for every other madness card.
	MadnessLife int

	// LoyaltyCostAdd is "Planeswalkers' loyalty abilities you activate
	// cost an additional [+N] to activate" (Carth the Lion, #6148): N
	// loyalty combined into the printed loyalty cost of every loyalty
	// ability its controller activates (CR 606.5).
	LoyaltyCostAdd int
	// LoyaltyCostAddSubtype narrows LoyaltyCostAdd to the loyalty
	// abilities of planeswalkers with this subtype: Tomik, Devoted to
	// Chaos's "Ral planeswalkers' loyalty abilities you activate cost an
	// additional +1 to activate" is `LoyaltyCostAdd: 1,
	// LoyaltyCostAddSubtype: "Ral"` (S7-22). Empty for every planeswalker.
	LoyaltyCostAddSubtype string

	// PromotesCommanderPartner is "Legendary partner (... The other one
	// is promoted to legendary.)" and "Create a Character (... It becomes
	// legendary and can be your commander.)" (S7-22): when this card is
	// one of a player's commanders, each other commander of theirs that
	// is not legendary becomes legendary as the game begins. The deck
	// checker reads the pairing off the oracle text
	// (deck/commander_variants.go); this is the game half.
	PromotesCommanderPartner bool

	// CommanderTaxInLife is "Rather than pay {2} for each previous time
	// you've cast this spell from the command zone this game, pay 2 life
	// that many times" (Liesa, Shroud of Dusk, #6151): the commander tax
	// (CR 903.8) is charged as 2 life per previous cast instead of {2}.
	CommanderTaxInLife bool

	// OpponentCommanderDamageMultiplier is "If an opponent would be dealt
	// commander damage, they receive triple that amount of commander
	// damage instead" (Triple Threat, S8-15): 3. A static of the
	// permanent, read while it is on the battlefield with its abilities.
	OpponentCommanderDamageMultiplier int

	// OldCompanion is "Old Companion — ... (You may cast this from outside
	// the game if this is companion without paying {3} first.)" (The
	// Companion of the Wilds, S10-03): while the card waits outside the
	// game as its owner's companion, they may cast it from there. The
	// deck condition is the companion's own (internal/deck).
	OldCompanion bool

	// SecretCommanders is Command From the Shadows' "Players play with
	// each of their commanders face down and secret until they cast them
	// for the first time." (S10-03): on a conspiracy that starts the game
	// face up, every commander is known to its owner alone until it is
	// cast (game/secret_commanders.go), and the lobby names none.
	SecretCommanders bool

	// ChosenPlayerCommanderLimit is "The chosen player's maximum Commander
	// size is one" (Spice Rack, S8-15): 1. The player is the permanent's
	// chosen player (AsEnters ChoosePlayerAsEnters). A static of the
	// permanent, read while it is on the battlefield with its abilities.
	ChosenPlayerCommanderLimit int

	// Activated is the list of CR 602 activated abilities the card
	// offers from the battlefield — the fourth ability type, added
	// in S21 sub-PR 2. Each entry declares its cost (tap, sacrifice
	// this / sacrifice another matching a spec, mana, life), an
	// optional target clause validated like a spell's, and the
	// Effect that runs when the ability resolves off the stack.
	//
	// Mana abilities do NOT belong here — they don't use the stack
	// (CR 605.3b) and keep their own ManaAbilities slot.
	//
	// Build the entries with the constructors in activated.go:
	//
	//	Activated: []ActivatedAbility{{
	//		Label: "Sacrifice a creature: This enchantment deals 1 damage to any target.",
	//		Cost:  SacrificeACreature(),
	//		Targets: TargetAny(),
	//		Effect: ...,
	//	}},
	Activated []ActivatedAbility

	// PoisonTolerance is the printed "Poison Tolerance +N" (Burn the
	// Phyresis, Drake with Set's Mechanic): while this permanent is on the
	// battlefield its controller loses to poison counters N higher than the
	// usual ten, and several add together (game/poison_tolerance.go).
	PoisonTolerance int

	// SpeedUncapped is the printed "Your speed can increase beyond 4"
	// (Gomif, Fast Racer): while this permanent is on the battlefield its
	// controller's speed is not capped at 4 (game/speed_uncapped.go).
	SpeedUncapped bool

	// NoMaxHandSize declares the printed static "You have no maximum
	// hand size" (Thought Vessel, Reliquary Tower, Spellbook,
	// Venser's Journal). True while the permanent is on the
	// battlefield; the controller skips the CR 402.2 cleanup-step
	// discard entirely.
	//
	// This is deliberately NOT a `Static` entry. Every other
	// continuous effect in the catalog modifies a characteristic of
	// an OBJECT, which is what the CR 613 layer engine models —
	// game.StaticAbility's Apply takes a *Characteristic and a
	// target *Card, and there is no seat in that signature. "You
	// have no maximum hand size" modifies a PLAYER, so it has no
	// characteristic to sit in and no layer to sit at.
	//
	// Rather than grow a parallel player-layer pipeline for one
	// clause, the engine DERIVES the answer: at cleanup it asks the
	// battlefield whether the active player controls any permanent
	// with this bit set (game.Game.EffectiveMaxHandSizeLocked, fed
	// by the game.CatalogNoMaxHandSize hook). Nothing is written to
	// Player.MaxHandSize, so nothing has to be restored when the
	// permanent leaves — which is what makes two copies, and one of
	// two leaving, come out right without any bookkeeping.
	//
	// Issue #338.
	NoMaxHandSize bool

	// NoMaxHandSizeWhen gates NoMaxHandSize on a designation (ADR
	// 0071's gate) — a Room's Steaming Sauna door (ADR 0103). Zero is
	// no gate. The Room constructor sets it; a card file seldom does.
	NoMaxHandSizeWhen game.Designation

	// HandSize declares the printed statics that SET or CHANGE a
	// player's maximum hand size, or reach a player other than the
	// controller (ADR 0113 §3, #2074): "your maximum hand size is two"
	// (Null Profusion), "each opponent's maximum hand size is reduced
	// by seven" (Jin-Gitaxias, Core Augur), "players have no maximum
	// hand size" (Price of Knowledge). NoMaxHandSize above stays the
	// shorthand for the controller-only "no maximum"; buildDef folds it
	// into this list.
	//
	// Not a Static entry, for NoMaxHandSize's reason: it modifies a
	// PLAYER. The engine folds every entry that reaches a player in
	// CR 613.11's timestamp order (game.Game.EffectiveMaxHandSizeLocked).
	// Register refuses a Set below zero and a Modify by zero.
	HandSize []game.HandSizeStatic

	// ManaPool declares the printed statics over a pool that decide what
	// is lost as steps and phases end (#2166): "players don't lose unspent
	// mana" (Upwelling), "you don't lose unspent green mana" (Omnath), and
	// "if you would lose unspent mana, that mana becomes colorless instead"
	// (Kruphix). Derived from the battlefield by the step-boundary sweep
	// (game/mana_keep.go), never stored.
	ManaPool []game.ManaPoolStatic

	// room marks a Spec built by Room (ADR 0103), so Register holds it
	// to the door-gate rules (checkRoomSpec). Unexported: a card file
	// gets it only by building its Spec with Room.
	room bool

	// PlayerKeywords declares a printed static that gives this
	// permanent's CONTROLLER an ability — "You have hexproof"
	// (Leyline of Sanctity, Aegis of the Gods), "You have protection
	// from everything" if a permanent ever prints it. True while the
	// permanent is on the battlefield and nowhere else.
	//
	//	PlayerKeywords: []string{"hexproof"},
	//
	// Engine ability TOKENS, in the vocabulary keywords.go and
	// protection.go already parse — a protection token is built with
	// game.ProtectionFromColor or spelled with the constants in
	// protection.go, never by hand, for the reason that file gives: a
	// token the closed grammar cannot parse grants nothing at all, so
	// a typo ships a card that looks finished and does nothing.
	//
	// NOT a `Static` entry, for exactly the reason NoMaxHandSize
	// above is not: game.StaticAbility's Apply takes a
	// *Characteristic and a target *Card, and a player is neither.
	// The engine derives the answer instead — it asks the battlefield
	// on every query, through the game.CatalogPlayerKeywords hook —
	// so two Leylines compose and one of them leaving cannot revoke
	// the other's grant. The GRANTED half of the same rule, "you gain
	// protection from everything until your next turn", is stored
	// instead and lives on game.Player.Statics.
	//
	// Three consumers read it and there is no fourth: targeting
	// (CR 702.11d / 702.16i), the CR 702.16e damage built-in, and
	// the CR 702.16c attachment check for an "enchant player" Aura.
	//
	// Issue #1197, ADR 0072's 2026-09-22 amendment.
	PlayerKeywords []string

	// PlayerKeywordsIf declares a printed static that gives this
	// permanent's CONTROLLER an ability only while a condition holds —
	// "During your turn, you and this creature have hexproof" (Gruul
	// Spellbreaker's player half; the creature half is an ordinary
	// Static entry):
	//
	//	PlayerKeywordsIf: []game.PlayerKeywordIf{YouHaveDuringYourTurn(KeywordHexproof)},
	//
	// Derived exactly as PlayerKeywords is, and read by the same walk:
	// the condition is asked on every query with the permanent as it is
	// now (CR 611.3a), so nothing is written to the player and nothing
	// has to be swept when the condition stops holding. Build entries
	// with YouHaveDuringYourTurn or YouHaveWhile; Register holds each
	// to PlayerKeywords' vocabulary and requires a condition and a
	// label.
	//
	// Issue #2013, ADR 0072's 2026-10-16 amendment.
	PlayerKeywordsIf []game.PlayerKeywordIf

	// PlayerLifeTotalLocked declares the printed static "Your life
	// total can't change" (CR 119.7, CR 119.8 — Platinum Emperion),
	// about this permanent's CONTROLLER. True while the permanent is
	// on the battlefield and nowhere else.
	//
	//	PlayerLifeTotalLocked: true,
	//
	// NOT a `Static` entry, and DERIVED rather than written, for
	// exactly the reasons NoMaxHandSize and PlayerKeywords above give:
	// game.StaticAbility's Apply takes a *Characteristic and a target
	// *Card and a player is neither, and a "set on enter, restore on
	// leave" design cannot answer "restore to what?" when a second
	// copy is out. The engine asks the battlefield on every query,
	// through the game.CatalogPlayerLifeTotalLocked hook.
	//
	// The GRANTED half of the same rule — "until your next turn, your
	// life total can't change" (Teferi's Protection, Teferi's
	// Reproach) — is stored instead, on game.Player.Statics, and is
	// written from a card file with the LockLifeTotal primitive.
	//
	// Issue #1200, ADR 0085.
	PlayerLifeTotalLocked bool

	// PlayerLifeFloorOne declares the printed static "Damage that would
	// reduce your life total to less than 1 reduces it to 1 instead"
	// (Sustaining Spirit), about this permanent's CONTROLLER. True while
	// the permanent is on the battlefield and nowhere else.
	//
	//	PlayerLifeFloorOne: true,
	//
	// DERIVED, for PlayerLifeTotalLocked's reasons: the engine asks the
	// battlefield on every query through game.CatalogPlayerLifeFloorOne.
	// Only damage is floored; the damage is still dealt in full, and a
	// "lose life" effect or a life payment is not floored. The GRANTED
	// half, "until end of turn" (Angel's Grace), is
	// Game.GrantLifeFloorForEffect.
	//
	// Issue #5770.
	PlayerLifeFloorOne bool

	// PlayerLifeFloorOneIfCreature declares Worship's printed static "If you
	// control a creature, damage that would reduce your life total to less
	// than 1 reduces it to 1 instead", about this permanent's CONTROLLER:
	// PlayerLifeFloorOne that applies only while that player controls a
	// creature (read through the layered view as the damage is dealt). True
	// while the permanent is on the battlefield and nowhere else; see
	// game/life_floor.go.
	PlayerLifeFloorOneIfCreature bool

	// DamageStaysThroughCleanup declares the printed static "Damage
	// isn't removed from this creature during cleanup steps" (CR 514.2 —
	// Ancient Adamantoise). Judged on the battlefield through
	// CatalogAbilityKey, so a permanent that lost its abilities is
	// cleaned as usual; a phased-out one is always cleaned (CR 702.26b).
	// Regeneration and leaving the battlefield still clear the damage.
	// Issue #2058.
	DamageStaysThroughCleanup bool

	// CreaturesKeepDamageThroughCleanup declares "Damage isn't removed
	// from creatures during cleanup steps" (Case of the Market Melee) and
	// OpponentsCreaturesKeepDamageThroughCleanup "...from creatures your
	// opponents control" (Patient Zero): CR 514.2's sweep skips every
	// creature the static covers, while its source keeps its abilities.
	// Judged through CatalogAbilityKey like DamageStaysThroughCleanup.
	CreaturesKeepDamageThroughCleanup          bool
	OpponentsCreaturesKeepDamageThroughCleanup bool

	// LoyaltyTwiceEachTurn declares the printed static "You may activate
	// the loyalty abilities of <this> twice each turn rather than only
	// once" (Urza, Planeswalker): CR 606.3's one-per-turn limit is two
	// for this permanent. Judged through CatalogAbilityKey, so a
	// permanent that lost its abilities is held to one. ADR 0145.
	LoyaltyTwiceEachTurn bool

	// YourPlaneswalkersLoyaltyTwiceEachTurn declares the printed static
	// "You may activate the loyalty abilities of planeswalkers you
	// control twice each turn rather than only once" (Oath of Teferi):
	// LoyaltyTwiceEachTurn's limit of two for every planeswalker this
	// permanent's controller controls, read live off the battlefield, so
	// a walker that arrives later is covered and one that changes hands
	// follows its new controller. Judged through CatalogAbilityKey.
	// #4184.
	YourPlaneswalkersLoyaltyTwiceEachTurn bool

	// YourPlaneswalkersLoyaltyTwiceWhileEnteredThisTurn declares "As long
	// as <this> entered this turn, you may activate the loyalty abilities
	// of planeswalkers you control twice this turn rather than only once"
	// (Quintorius, Fate Splitter): YourPlaneswalkersLoyaltyTwiceEachTurn
	// gated on the source's entry this turn (S8-32).
	YourPlaneswalkersLoyaltyTwiceWhileEnteredThisTurn bool

	// YouAssignAttackersDamage declares the printed static "Rather than
	// the attacking player, you assign the combat damage of each creature
	// attacking you. You can divide that creature's combat damage as you
	// choose among any of the creatures blocking it." (Defensive
	// Formation): CR 702.22j's banding division, handed to this
	// permanent's controller for every creature attacking them that is
	// blocked by two or more creatures. Judged through CatalogAbilityKey.
	// #6192, ADR 0224 amendment 2026-11-25.
	YouAssignAttackersDamage bool

	// UnblockedAssignsToACreature declares the printed "If this creature
	// is unblocked, you may have it assign its combat damage to a creature
	// defending player controls." (Cunning Giant): its controller is asked,
	// in the combat damage step, for all of its damage to one such creature
	// or to what it attacks. Judged through CatalogAbilityKey. #6192.
	UnblockedAssignsToACreature bool

	// DividesAmongDefender declares the printed "You may assign this
	// creature's combat damage divided as you choose among defending
	// player and/or any number of creatures they control." (Butcher
	// Orgg): its controller is asked, in the combat damage step, for any
	// division among the defending player and that player's creatures,
	// or for the damage it would assign anyway. Judged through
	// CatalogAbilityKey. S82 seam S10-19.
	DividesAmongDefender bool

	// ActivateAsThoughHaste declares the printed static "You may
	// activate abilities of creatures you control as though those
	// creatures had haste" (Thousand-Year Elixir, #3928): CR 302.6 no
	// longer stops its controller paying a {T} or {Q} cost of a creature
	// they control. The creatures gain no haste and still can't attack
	// the turn they arrive (CR 609.4). Judged through CatalogAbilityKey.
	ActivateAsThoughHaste bool

	// ActivateAsThoughHasteOthers is ActivateAsThoughHaste over OTHER
	// creatures only: "You may activate abilities of other creatures you
	// control as though those creatures had haste" (Dynaheir, Invoker
	// Adept, #6094). The permanent's own abilities are not reached.
	ActivateAsThoughHasteOthers bool

	// FullTextOfTopGraveyardCreature declares the printed static "As long
	// as the top card of your graveyard is a creature card, this creature
	// has the full text of that card and has the text …" (CR 612.6,
	// Volrath's Shapeshifter, #6233). Keep names the Grants entry holding
	// the text it keeps. The engine materialises the other card's values
	// on top of the copies on every layer recompute (game/full_text.go).
	FullTextOfTopGraveyardCreature *game.FullTextStatic

	// EnchantedIsCopyOf declares an Aura's printed static "Enchanted
	// permanent is a <card>. (It's no longer anything else.)" (Ensoul
	// Ring, S9-10): the enchanted permanent is a copy of that catalog
	// card in layer 1 for as long as the Aura is attached to it
	// (game/static_aura_copy.go).
	EnchantedIsCopyOf *game.EnchantedCopy

	// ExtraVote declares the printed static "While voting, you get an
	// additional vote" (game.ExtraVoteYouGet, Brago's Representative)
	// or "While voting, you may vote an additional time"
	// (game.ExtraVoteYouMay, Ballot Broker): CR 701.38d, ADR 0146.
	// Judged through CatalogAbilityKey, so a permanent that lost its
	// abilities gives no extra vote.
	ExtraVote game.ExtraVote

	// OpponentsFaceVillainousChoicesAgain declares the printed static
	// "If an opponent would face a villainous choice, they face that
	// choice an additional time" (The Valeyard): CR 701.55c, #3140. Each
	// such permanent adds one question to every opponent's villainous
	// choice, counted when the choice is faced. Judged through
	// CatalogAbilityKey, so a permanent that lost its abilities adds
	// none.
	OpponentsFaceVillainousChoicesAgain bool

	// ChoosesGuessOutcome declares the printed static "If you would
	// guess a card, instead just choose the outcome you want" (The Fact
	// Checker, S82 S11-15, owner answer Q32 (a)). Every guess prompt the
	// catalog asks reads it through ChoosesGuessOutcome: its controller
	// answers knowing what the guess is about, so the answer they give
	// is the outcome they want. Judged through CatalogAbilityKey, so a
	// permanent that lost its abilities changes nothing.
	ChoosesGuessOutcome bool

	// CastsTogetherWith is the oracle ID of the card this one is cast
	// together with as one spell, and CastsTogetherTypeLine the type
	// line the two print together: B.F.M. (Big Furry Monster), one
	// creature printed across two cards (S82 S11-15, owner answer Q30
	// (a), game/two_card_spell.go). The half with the mana cost is cast,
	// the other is combined into the spell from the hand, and a half
	// never enters the battlefield alone. Pair it with
	// CastsTogetherCondition as the cast condition.
	CastsTogetherWith     string
	CastsTogetherTypeLine string

	// ControlsOpponentsSearches declares Opposition Agent's two printed
	// statics (CR 723.2, #3998, ADR 0166's 2026-10-16 amendment): "You
	// control your opponents while they're searching their libraries"
	// and "While an opponent is searching their library, they exile
	// each card they find. You may play those cards for as long as they
	// remain exiled, and you may spend mana as though it were mana of
	// any color to cast them." The engine does both in its one search
	// primitive (game/search_control.go): a search prompt an opponent
	// owes over their own library is this permanent's controller's to
	// answer while it is open, and the cards found are exiled face up
	// with a play permission for that controller. Judged through
	// CatalogAbilityKey, so a permanent that lost its abilities does
	// neither.
	ControlsOpponentsSearches bool

	// OpponentsSearchTopN declares Aven Mindcensor's "If an opponent
	// would search a library, that player searches the top N cards of
	// that library instead" (#6090, CR 701.23a, 614.1). The engine
	// narrows every search in its one search primitive
	// (game/search_top_n.go). Judged through CatalogAbilityKey, so a
	// permanent that lost its abilities narrows nothing.
	OpponentsSearchTopN int

	// OpponentsCantSearchLibraries declares Stranglehold's "Your opponents
	// can't search libraries" (CR 701.23a, 101.2). The engine stops every
	// search an opponent of the permanent's controller makes of a library,
	// in its one search primitive (game/search_cant.go): the search finds
	// nothing, the card's "then shuffle" still shuffles, and no search is
	// recorded. Judged through CatalogAbilityKey, so a permanent that lost
	// its abilities blocks nothing.
	OpponentsCantSearchLibraries bool

	// PlayersCantSearchLibraries declares Leonin Arbiter's "Players can't
	// search libraries" (#6247): every player, its controller included.
	// With an IgnorableEffect whose ManaCost is "{2}" it is the whole
	// card: "Any player may pay {2} for that player to ignore this effect
	// until end of turn" (CR 116.2d, game/ignore_effect.go).
	PlayersCantSearchLibraries bool

	// AttackingPlayerChoosesBlocks declares Invasion Plans' "The attacking
	// player chooses how each creature blocks each combat": in every
	// declare blockers step the active player declares the blocks of every
	// other defending player, as a Master Warcraft does (CR 509.1a,
	// game/declaration_control.go), for as long as the permanent is on the
	// battlefield. Judged through CatalogAbilityKey.
	AttackingPlayerChoosesBlocks bool
	// OpponentsCantCauseSearch declares Ashiok, Dream Render's "Spells and
	// abilities your opponents control can't cause their controller to
	// search their library." (search_cant_cause.go).
	OpponentsCantCauseSearch bool

	// DrawsFromBottom declares River Song's "You draw cards from the
	// bottom of your library rather than the top" (#6089): each draw its
	// controller performs takes the bottom card (game/draw_from_bottom.go).
	// Judged through CatalogAbilityKey as each draw is made.
	DrawsFromBottom bool

	// DrawsFromAnywhere declares Heart of a Duelist's "You may draw cards
	// from anywhere in your library": each draw its controller performs
	// asks which card, counted from the top, without looking
	// (game/draw_from_anywhere.go). Judged through CatalogAbilityKey as
	// each draw is made.
	DrawsFromAnywhere bool

	// DamageCantBePrevented declares this permanent's printed "damage
	// can't be prevented" statics (CR 615.12, ADR 0107 §5):
	//
	//	DamageCantBePrevented: DamageCantBePreventedStatic(),          // Leyline of Punishment
	//	DamageCantBePrevented: CombatDamageCantBePrevented(),          // Frenzied Baloth
	//	DamageCantBePrevented: CombatDamageByYourCreaturesCantBePrevented(), // Questing Beast
	//	DamageCantBePrevented: DamageByThisCantBePrevented(),          // Excruciator
	//
	// Read from the battlefield through game.CatalogUnpreventableDamage,
	// keyed by CatalogAbilityKey. A spell's own "the damage can't be
	// prevented" is a mark on its DealDamage, not this.
	DamageCantBePrevented []game.UnpreventableDamageStatic

	// CantGainLife declares this permanent's printed "can't gain life"
	// statics (CR 119.7, ADR 0107 §5, #1880):
	//
	//	CantGainLife: PlayersCantGainLife(),          // Leyline of Punishment
	//	CantGainLife: OpponentsCantGainLife(),        // Erebos, God of the Dead
	//	CantGainLife: EnchantedPlayerCantGainLife(),  // Grievous Wound
	//
	// Read from the battlefield through game.CatalogCantGainLife, keyed
	// by CatalogAbilityKey. The "this turn" and "for the rest of the
	// game" forms are stored instead (PlayersCantGainLifeThisTurn,
	// PlayerCantGainLifeForRestOfGame).
	CantGainLife []game.CantGainLifeStatic

	// PlayersCantBecomeMonarch is a printed "Players can't become the
	// monarch" static (Fioran Reformist's democracy, S82 seam S8-13):
	// while this permanent is on the battlefield nobody becomes the
	// monarch. Read through game.CatalogPlayersCantBecomeMonarch.
	PlayersCantBecomeMonarch bool

	// DrawLimits declares this permanent's printed draw restrictions
	// (CR 121.2b, #3927):
	//
	//	DrawLimits: EachOpponentCantDrawMoreThanOneCardEachTurn(), // Narset, Parter of Veils
	//	DrawLimits: EachPlayerCantDrawMoreThanOneCardEachTurn(),   // Spirit of the Labyrinth
	//	DrawLimits: PlayersCantDrawCards(),                        // Maralen of the Mornsong
	//
	// Read from the battlefield through game.CatalogDrawLimits, keyed by
	// CatalogAbilityKey, before each individual draw's replacement
	// window: a draw the cap forbids is not performed (draw_limit.go).
	DrawLimits []game.DrawLimitStatic

	// VentureLimits declares this permanent's printed "Each opponent
	// can't venture into the dungeon more than once each turn" (Keen-Eared
	// Sentry, #4100). Read from the battlefield through
	// game.CatalogVentureLimits, keyed by CatalogAbilityKey, as each
	// venture begins: a venture the limit forbids is not performed
	// (game/venture_limit.go).
	VentureLimits []game.VentureLimitStatic

	// DamageAsThough declares this permanent's printed "damage is dealt
	// as though its source had wither / infect" statics (CR 120.3, 609.4,
	// ADR 0108 §10):
	//
	//	DamageAsThough: AllDamageAsThoughWither(),                    // Everlasting Torment
	//	DamageAsThough: DamageToYouAsThoughInfectAtOrBelowZeroLife(), // Phyrexian Unlife
	//
	// Read from the battlefield through game.CatalogDamageAsThough, keyed
	// by CatalogAbilityKey, as each damage event lands. The source gains
	// no ability (CR 609.4).
	DamageAsThough []game.DamageAsThoughStatic

	// AnyColorSpend declares this permanent's printed "you may spend
	// mana as though it were mana of any color" statics (CR 609.4b,
	// #1600, ADR 0066's 2026-10-02 amendment):
	//
	//	AnyColorSpend: YouMaySpendManaAsAnyColor(),            // Chromatic Orrery
	//	AnyColorSpend: PlayersMaySpendManaAsAnyColor(),        // Mycosynth Lattice
	//	AnyColorSpend: YouMaySpendManaAsAnyColorToCast(        // Oath of Nissa
	//	    "planeswalker spells", "Planeswalker"),
	//
	// Read from the battlefield at every payment through
	// game.CatalogAnyColorSpend, keyed by CatalogAbilityKey: spells,
	// activated and mana abilities, special actions, attack taxes and
	// "unless pays" costs alike. A cast PERMISSION's "spend mana as
	// though it were mana of any color to cast that spell" (Breeches,
	// impulse exile) is CastPermission.AnyColor, not this.
	AnyColorSpend []game.AnyColorSpendStatic

	// CastAs declares this card's "you may cast <cards> as though they
	// were <another card>" (S82 GAP8 seam S8-25, game/cast_as.go): Form of
	// the Mulldrifter, Richard Garfield, Ph.D., Fourth Stage of Magic
	// Design, Dakkon Blackblade Avatar. Pure data; read from the
	// battlefield and the command zone through game.CatalogCastAs.
	CastAs []game.CastAsPermission

	// TokenTreatments declares "You may treat <A> tokens as though they
	// were <B> tokens and vice versa" (S82 GAP12, Bin Chicken;
	// game/token_treatment.go). Register records each pair for the
	// engine's tallies.
	TokenTreatments []game.TokenTreatment

	// LifeForMana declares this permanent's printed "for each {B} in a
	// cost, you may pay 2 life rather than pay that mana" static
	// (CR 107.4f, ADR 0131):
	//
	//	LifeForMana: YouMayPayLifeForMana("B"), // K'rrik, Son of Yawgmoth
	//
	// Read from the battlefield at every mana payment through
	// game.CatalogLifeForMana, keyed by CatalogAbilityKey: a {B} (or the
	// {B} half of a hybrid symbol) in a cost its controller pays becomes
	// payable with 2 life, claimed at announcement as for a printed
	// Phyrexian symbol. Never generic mana. The price shown stays
	// printed.
	LifeForMana []game.LifeForManaStatic

	// LegendRuleExemptions declares a printed "the legend rule doesn't
	// apply" static (CR 704.5j):
	//
	//	LegendRuleExemptions: LegendRuleDoesntApplyToYours(), // Mirror Box
	//	LegendRuleExemptions: LegendRuleDoesntApply(),        // Mirror Gallery
	//
	// Read from the battlefield at every legend-rule check through
	// game.CatalogLegendRuleExemptions, keyed by CatalogAbilityKey.
	LegendRuleExemptions []game.LegendRuleExemption

	// ZeroLoyaltyExemptions declares a printed "planeswalkers you
	// control aren't put into their owners' graveyards for having 0
	// loyalty" static (CR 704.5i, #2797):
	//
	//	ZeroLoyaltyExemptions: PlaneswalkersSurviveZeroLoyalty(), // Sanctum Lurker
	//
	// Read from the battlefield by the state-based pass whenever it meets
	// a planeswalker with no loyalty, through
	// game.CatalogZeroLoyaltyExemptions, keyed by CatalogAbilityKey.
	ZeroLoyaltyExemptions []game.ZeroLoyaltyExemption

	// DamageLastLoyalty declares a printed "if damage dealt to a
	// planeswalker you control … would result in all loyalty counters on
	// it being removed, instead all but one of those counters are
	// removed" static (CR 120.3c, 120.4c, #5646):
	//
	//	DamageLastLoyalty: DamageLeavesChosenTypeAPlaneswalkersLastLoyaltyWhileYouControlACreature(), // Deification
	//
	// Read from the battlefield as damage lands on a planeswalker,
	// through game.CatalogDamageLastLoyalty, keyed by CatalogAbilityKey.
	DamageLastLoyalty []game.DamageLastLoyaltyStatic

	// OpponentEffectProtections declares a printed "spells and abilities
	// your opponents control can't cause you to discard cards / sacrifice
	// permanents" static (#2178):
	//
	//	OpponentEffectProtections: CantBeMadeToSacrifice(),          // Sigarda
	//	OpponentEffectProtections: CantBeMadeToDiscardOrSacrifice(), // Tamiyo
	//
	// Read from the battlefield whenever an effect asks its controller to
	// discard or sacrifice, through game.CatalogOpponentEffectProtections.
	// Costs and rule-driven moves (cleanup discard, state-based actions)
	// never ask it.
	OpponentEffectProtections []game.OpponentEffectProtection

	// TriggerTokenProtections declares a printed "Triggered abilities you
	// control can't cause you to sacrifice or exile creature tokens you
	// control." static (#6099):
	//
	//	TriggerTokenProtections: TriggersCantSacrificeOrExileYourCreatureTokens(), // The Master, Multiplied
	//
	// Read from the battlefield whenever a triggered ability its controller
	// controls would make them sacrifice or exile a creature token, through
	// game.CatalogTriggerTokenProtections. Costs never ask it.
	TriggerTokenProtections []game.TriggerTokenProtection

	// GameEndGates declares a printed static "you can't lose the
	// game" / "your opponents can't win the game" (CR 104.3 —
	// Platinum Angel, Herald of Eternal Dawn, Abyssal Persecutor).
	// True while the permanent is on the battlefield and nowhere else.
	//
	//	GameEndGates: YouCantLoseOpponentsCantWin(),
	//
	// Scopes are relative to the permanent's CONTROLLER. DERIVED
	// rather than written, for the reasons PlayerLifeTotalLocked
	// above gives: the engine asks the battlefield at every loss and
	// every win through game.CatalogGameEndGates, keyed by
	// CatalogAbilityKey, so two Angels compose, one leaving can't
	// revoke the other's gate, and an Angel that lost its abilities
	// gates nothing. The GRANTED half — "you can't lose the game this
	// turn" (Angel's Grace) — is game.Game.GrantGameEndGateForEffect.
	//
	// Issue #749, ADR 0057 Decision 4.
	GameEndGates []game.GameEndGate

	// GameActionReplacements declares a printed static "If you would lose
	// the game, instead …" (The Golden Throne) or "If you would planeswalk,
	// instead …" (Susan Foreman), #6096. Read off the battlefield through
	// game.CatalogGameActionReplacements; see game_action_replacements.go.
	GameActionReplacements []game.GameActionReplacement

	// CoinFlipRules declares a printed static over the coins its controller
	// flips: Edgar, King of Figaro's "Two-Headed Coin — The first time you
	// flip one or more coins each turn, those coins come up heads and you
	// win those flips."
	//
	//	CoinFlipRules: []game.CoinFlipRule{{Label: "Two-Headed Coin", FirstTimeEachTurn: true, HeadsAndWin: true}},
	//
	// DERIVED, not stored: the engine asks the battlefield, through
	// game.CatalogCoinFlipRules keyed by CatalogAbilityKey, each time its
	// controller flips (called or uncalled), so the rule ends with the
	// permanent or its abilities. See game/coin_flip_rules.go.
	CoinFlipRules []game.CoinFlipRule

	// DiceModifiers declares a printed "you may ... to reroll / increase /
	// decrease a die" (CR 706.2a, 706.2b): Monitor Monitor's "Once each
	// turn, you may pay {1} to reroll one or more dice you rolled."
	//
	//	DiceModifiers: []game.DiceModifier{{Label: "Monitor Monitor", Reroll: true, Several: true, OncePerTurn: true, Mana: "{1}"}},
	//
	// DERIVED, not stored: every roll through the dice door asks the
	// battlefield, through game.CatalogDiceModifiers keyed by
	// CatalogAbilityKey, in the window between the roll and its result.
	// See game/dice_modifiers.go.
	DiceModifiers []game.DiceModifier

	// WantsDistinctColors declares a spell that READS the colours of
	// the mana that paid for it: converge (CR 207.2c — Painful
	// Truths, Bring to Light) and sunburst (CR 702.44 — Etched
	// Oracle). Nothing else in the game does (#761).
	//
	// What it changes is the PAYMENT, not the effect: the cast gate
	// pays the generic half of the cost with colours it has not spent
	// yet instead of the usual colourless-first order, so a Painful
	// Truths cast out of a five-colour pool converges for five rather
	// than for two. The effect itself reads ctx.ColorsSpent() and
	// does not care how the mana got there.
	//
	// A DECLARATION rather than something inferred from the oracle
	// text, for the reason DerivesFromOtherSources is one: a text
	// scan quietly stops matching when a card words the clause
	// differently, and a converge spell that counts one colour fails
	// silently.
	//
	// Adamant (CR 207.2c — "at least three red mana") deliberately
	// does NOT set it. Spreading colours is the opposite of what
	// adamant wants, and concentrating them is a different strategy
	// again; the honest answer for now is that adamant reads what the
	// player happened to spend.
	WantsDistinctColors bool

	// ReadsManaSpent declares what this card reads of the mana spent to
	// cast a spell or activate an ability (#3855, ADR 0068 amendment
	// 2026-10-15): its own payment (game.ReadsOwnPayment — sunburst,
	// converge, adamant, Memory Deluge, "if no mana was spent to cast
	// it"), the payments of spells it watches being cast
	// (game.ReadsYourCasts / ReadsOpponentsCasts / ReadsEveryCast —
	// Vexing Bauble, Coin of Mastery, Lux Artillery), its own
	// activations' (game.ReadsOwnActivations — Protective Sphere).
	//
	// It is what makes a WAIVED payment ask: when a cast or activation
	// is let through short (strict off, or Cast anyway) and something
	// reads its payment, the caster is asked what they paid outside the
	// pool, or whether they cast it without paying its mana cost, and
	// the record becomes exact. A cast nothing reads stays one click.
	//
	// Every card file that reads the mana spent must say something
	// here, including the two declarations that never ask:
	// game.ReadsPoolManaOnly for a reader of Treasure mana or of a spend
	// rider's token, which a paper payment can never be, and
	// game.ReadsAnotherSpellsAmount for a card that reads the amount
	// spent on a spell it did not watch being cast (Mana Sculpt).
	// TestManaSpentReadersDeclareIt enforces it by scanning the source,
	// so a new reader cannot forget.
	ReadsManaSpent game.ManaSpentReads

	// WantsManaFrom declares the kinds of mana SOURCE this card's own
	// text reads back — game.ManaSourceTreasure for "if mana from a
	// Treasure was spent to cast it" (Hired Hexblade, Jaded
	// Sell-Sword, Devour Intellect), ManaSourceCreature for Inga and
	// Esika's "three or more mana from creatures" (#1212).
	//
	// Like WantsDistinctColors above it changes the PAYMENT and not
	// the effect, and it changes it even more softly: the auto-tapper
	// prefers a matching source when it has a free choice, as a
	// tiebreak after the frozen and restrictiveness orderings and
	// never as a filter. The set of sources it may plan is untouched,
	// so a cast that was payable stays payable and one that was not
	// stays not — see game.autoTapPreferringLocked.
	//
	// It is not the reader. The card still asks
	// ctx.ManaSpent().FromTreasure() (or ManaSpentToCastThis() from
	// an enters trigger) and gets the truth: a Hired Hexblade whose
	// controller tapped two Swamps by hand draws no card, wish or no
	// wish.
	//
	// Zero for every card that does not read its payment's sources,
	// which is all but about twenty of them.
	WantsManaFrom game.ManaSourceKinds

	// WantsColors declares the colours this card's own text reads back
	// from the mana that paid for it — "if {R} was spent to cast it"
	// (Gruul Scrapper, Boros Fury-Shield, Moonhold, River's Grasp,
	// Ribbons of Night) and adamant's "at least three {R}" (Slaying
	// Fire). Uppercase WUBRG letters (#3853).
	//
	// WantsDistinctColors' sibling for the readers that count one
	// colour and not the spread: the auto-tapper recruits a source of a
	// named colour for a generic pip it has a free choice of, and the
	// floating pool spends a named-colour mana on the generic half
	// before one of another colour.
	//
	// Like WantsManaFrom it changes the PAYMENT and not the effect, and
	// as softly: an ORDERING that never adds or drops a source, so the
	// cast is payable exactly when it was (game.autotap_wish.go). The
	// card still reads ctx.ManaSpentOfColor and gets the truth — a Gruul
	// Scrapper paid by hand with two Forests and a Sol Ring has no haste,
	// wish or no wish.
	//
	// Not set for a card whose cost already NAMES the colour (the pip
	// pays it whatever the planner does), and not for converge or
	// sunburst, which count the spread and set WantsDistinctColors.
	//
	// The one exception is a colour read off the mana spent on a
	// restricted {X} (#3941, Soul Burn's "the amount of {B} spent on X",
	// beside a printed {B}): the pip pays the {B}, but X is paid with
	// black and/or red, and the declared colour is the one the payment
	// puts on X first (game.ManaSpendContext.favoredOnX).
	WantsColors []string

	// WantsColorCount is how many mana of each WantsColors colour the
	// text asks for (#7330): leave it 0 for "if {R} was spent" (one is
	// enough), 3 for adamant, 7 for Sundering Stroke, and
	// game.WantsEveryColoredMana for a card that counts all of it (Soul
	// Burn). The auto-tapper then lets a held card or an exact payment
	// have a coloured source beyond that number, and every one of them
	// when the plan falls short of it. An ordering hint like WantsColors.
	WantsColorCount int

	// AdditionalLandPlays declares the printed static "you may play
	// an additional land on each of your turns" — 1 for Exploration,
	// 2 for Azusa, Lost but Seeking. Counted while the permanent is
	// on the battlefield; its controller's land-play allowance rises
	// by this much (CR 305.2).
	//
	// Deliberately NOT a `Static` entry, for exactly the reasons
	// NoMaxHandSize above is not: it modifies a PLAYER, not an
	// object, so the CR 613 layer engine has no characteristic for
	// it and no layer for it to sit at. The engine DERIVES it
	// instead — game.Game.EffectiveLandDropsLocked sums this over the
	// permanents a player controls, through the
	// game.CatalogAdditionalLandPlays hook — so two Explorations
	// compose and one of them leaving does not take the other's
	// grant with it.
	//
	// Added by #500, which made the land-drop limit enforceable at
	// all. No card sets it yet; Exploration and Azusa are now a
	// one-line Spec each rather than an engine change.
	AdditionalLandPlays int

	// AdditionalLandPlaysNeedsAnother makes AdditionalLandPlays
	// conditional: it counts only while the controller controls another
	// permanent with this creature type — Thranduil's Company's "as long
	// as you control another Elf, you may play an additional land on
	// each of your turns" is "Elf". Empty is unconditional. The check is
	// the engine's, in EffectiveLandDropsLocked, read live on every land
	// play, so the extra drop comes and goes with the other creature.
	AdditionalLandPlaysNeedsAnother string

	// AdditionalLandPlaysForEachPlayer makes AdditionalLandPlays count
	// for EVERY player, not only the controller: Rites of Flourishing's
	// "each player may play an additional land on each of their turns".
	// Read by EffectiveLandDropsLocked through ConditionalLandPlays'
	// EachPlayer, so it lasts exactly as long as the permanent stays.
	// Not combined with AdditionalLandPlaysNeedsAnother.
	AdditionalLandPlaysForEachPlayer bool

	// AdditionalLandPlaysAtCharge makes AdditionalLandPlays count only
	// while the permanent has this many charge counters: a station card's
	// "3+ | You may play an additional land on each of your turns"
	// (Exploration Broodship). Read live by EffectiveLandDropsLocked.
	// Not combined with the other two conditions.
	AdditionalLandPlaysAtCharge int

	// AdditionalLandPlaysAtLevel makes AdditionalLandPlays count only
	// while the permanent is a Class of at least this level (CR 716.2a):
	// Druid Class's level 2. Read live by EffectiveLandDropsLocked. Not
	// combined with the other conditions.
	AdditionalLandPlaysAtLevel int

	// AdditionalLandPlaysForPlanarChoice makes AdditionalLandPlays count
	// for each player whose last choice recorded on this face-up planar
	// card is this word (game.ConditionalLandPlays.PlanarChoice): Two
	// Streams Facility's "each player who last chose green anchor may
	// play an additional land during each of their turns" (S82 #5473).
	// Not combined with the other conditions.
	AdditionalLandPlaysForPlanarChoice string

	// CastPermissions declares the STANDING cast and play permissions
	// this permanent grants its controller while it is on the
	// battlefield (ADR 0066) — "each nonland card in your graveyard
	// has escape" (Underworld Breach), "you may play lands and cast
	// spells from the top of your library" (Bolas's Citadel).
	//
	// Scope is forced to game.ScopeStanding and the window to "while
	// the source remains", because that is what a permanent's static
	// ability means: the engine re-derives these from the battlefield
	// on every query, so two Underworld Breaches compose, one of them
	// leaving does not revoke the other's permission, and there is no
	// duration to expire. A per-INSTANCE permission (Snapcaster's
	// flashback for one card, impulse exile) is granted by an EFFECT
	// instead — game.Game.GrantCastPermissionOverCardForEffect.
	//
	// Narrow which cards qualify with game.PermissionFilter, price the
	// cast with AltCostKey / Cost / LifeEqualToManaValue /
	// ExileOtherFromGraveyard, and set TopOfLibraryOnly for a library
	// permission (CR 401.5). A library permission ALSO needs
	// LibraryTopVisible below: a card you cannot see is a card you
	// cannot play, and every printed card carries both halves.
	CastPermissions []game.CastPermission

	// GatedCastPermissions is CastPermissions for a permission gated by
	// an ADR 0071 designation and/or a card Condition (#1314) —
	// Fortune Teller's Talent's level-2 line, gated by BOTH `Level(2)`
	// and "as long as you've cast a spell this turn":
	//
	//	GatedCastPermissions: []game.CastPermissionGate{{
	//	    Permission: game.CastPermission{Zone: game.ZoneLibrary, TopOfLibraryOnly: true},
	//	    ActiveWhen: Level(2),
	//	    Condition:  hasCastASpellThisTurn,
	//	}},
	//
	// A separate slot from CastPermissions rather than a gate field on
	// the same struct, because game.CastPermission is ALSO the type
	// STORED on a player and mirrored into the snapshot —
	// game.CastPermissionGate's own doc comment has the argument.
	// Everything else about a gated entry — Scope, Duration, the
	// LibraryTopVisible requirement for a library permission — is
	// exactly as CastPermissions above.
	GatedCastPermissions []game.CastPermissionGate

	// CastTimings declares the per-player cast-TIMING statements this
	// permanent makes while it is on the battlefield (#1195, ADR 0066's
	// 2026-09-22 amendment) — "you may cast spells as though they had
	// flash" (Vedalken Orrery, Leyline of Anticipation), "you may cast
	// creature spells as though they had flash" (Yeva), "each opponent
	// can cast spells only any time they could cast a sorcery" (Teferi,
	// Time Raveler).
	//
	// Build one with CastAsThoughFlash / OpponentsCastAtSorcerySpeed
	// and friends in cast_timing.go rather than by hand: the
	// constructors carry the Affects clause and the printed label,
	// which are the two halves a card file gets wrong.
	//
	// The window is forced to "while the source remains" for the
	// reason CastPermissions above is: a permanent's static ability is
	// re-derived from the battlefield on every query, so two Orreries
	// compose and one leaving cannot revoke the other's. A statement
	// that OUTLIVES its source — Emergence Zone's "this turn", Teferi's
	// +1 — is granted by an EFFECT instead, with GrantCastTiming.
	CastTimings []game.CastTimingRule

	// GrantedAlternativeCosts declares the alternative costs (CR 118.9)
	// this permanent offers its controller for each spell they cast
	// while it is on the battlefield (ADR 0118 §3, #2163): "You may pay
	// {W}{U}{B}{R}{G} rather than pay the mana cost for spells you cast"
	// (Jodah, Archmage Eternal; Fist of Suns), "You may cast spells from
	// your hand without paying their mana costs" (Omniscience).
	//
	// Build one with PayWUBRGForSpellsYouCast or
	// CastFromHandWithoutPayingManaCost (granted_alternative_cost.go)
	// rather than by hand: the key is an on-disk identity. Derived from
	// the battlefield on every query, for the reason CastPermissions
	// gives. The offer is claimable only where the spell's printed mana
	// cost could be paid (CR 118.9a), keeps the spell's own timing, and
	// takes commander tax and cost modifiers on top (CR 118.9d).
	GrantedAlternativeCosts []game.GrantedAlternativeCost

	// OpeningHand declares the CR 103.6 action this card offers from its
	// owner's opening hand (ADR 0133): "If this card is in your opening
	// hand, you may begin the game with it on the battlefield" — every
	// Leyline — and Gemstone Caverns' version with its two riders.
	// Build one with BeginTheGameOnTheBattlefield (opening_hand.go).
	//
	// Asked once, when the mulligan window closes, of the seat holding
	// the card, in turn order from the starting player. Nothing about it
	// is read once the game has begun, so a card that is cast, drawn or
	// returned to a hand later is an ordinary card. Chancellor-style
	// "you may reveal this card from your opening hand" is a different
	// shape and has no slot yet.
	OpeningHand *game.OpeningHandAction

	// ChoosesCommanderColor declares CR 903.4b's "If <this> is your
	// commander, choose a color before the game begins. <This> is the
	// chosen color." (The Prismatic Piper, Faceless One, Clara Oswald.)
	// The deck checker reads the printed sentence itself
	// (internal/deck/commander_color.go); this is the engine's half: the
	// colour is revealed or asked for when the mulligan window closes,
	// and the card is that colour in every zone (game/commander_color.go).
	ChoosesCommanderColor bool

	// MulliganExileHand declares Serum Powder's "Any time you could
	// mulligan and this card is in your hand, you may exile all the
	// cards from your hand, then draw that many cards. (You can do this
	// in addition to taking mulligans.)" The engine offers the seat
	// deciding on its opening hand a third answer beside keep and
	// mulligan while a card declaring it is in that hand
	// (game/mulligan_exile_hand.go, #6126).
	MulliganExileHand bool

	// MulliganRevealLookTop declares No-Regrets Egret's "Any time you
	// could mulligan and this card is in your hand, you may reveal it.
	// If you do, look at the top N cards of your library." N; the engine
	// offers the deciding seat a further answer in the mulligan window
	// (game/mulligan_look_top.go, S9-13).
	MulliganRevealLookTop int

	// ReverseMiracleCost declares Sunimret's "Reverse miracle <cost>": the
	// search prompt offers the card while it began the search at the
	// bottom of its owner's library, cast for this cost only
	// (game/reverse_miracle.go, S9-13). The card also lists the matching
	// game.AlternativeCost (Key game.AltCostKeyReverseMiracle, SpellCondition
	// game.ReverseMiracleCastOpen).
	ReverseMiracleCost string

	// ScrycastCost declares Biting Remark's "Scrycast <cost>": the scry
	// prompt offers the card while its owner sees it scrying, cast for
	// this cost only (game/scry_cast.go, S9-13). The card also lists the
	// matching game.AlternativeCost (Key game.AltCostKeyScrycast,
	// SpellCondition game.ScrycastOpen).
	ScrycastCost string

	// LibraryTopVisible declares the printed clause that makes this
	// permanent's controller's top library card visible (CR 401.5) —
	// game.LibraryTopOwner for "you may look at the top card of your
	// library any time" (Realmwalker, Bolas's Citadel),
	// game.LibraryTopRevealed for "play with the top card of your
	// library revealed" (Oracle of Mul Daya, Courser of Kruphix), and
	// game.LibraryTopRevealedEachPlayer for "players play with the top
	// card of their libraries revealed" (Field of Dreams), which reveals
	// every player's top card, not only its controller's.
	//
	// Deliberately NOT a `Static` entry, for the reason
	// AdditionalLandPlays above is not: it is a fact about a PLAYER
	// and a zone position, not a characteristic of an object, so the
	// CR 613 layer engine has nowhere to put it. Derived from the
	// battlefield on every query instead (game.LibraryTopVisibilityLocked),
	// which also means the answer is always about whatever is on top
	// NOW — no library mutation has to invalidate anything.
	LibraryTopVisible game.LibraryTopVisibility

	// LibraryTopVisibleWhen gates LibraryTopVisible by a designation:
	// "Solved — You may look at the top card of your library any time"
	// (Case of the Locked Hothouse). The zero value is no gate.
	LibraryTopVisibleWhen game.Designation

	// LibraryTopVisibleIf gates LibraryTopVisible by the top card itself:
	// "As long as the top card of your library is a Faerie or instant card,
	// you may look at it any time" (Oura, the Imitator). Nil is no gate.
	LibraryTopVisibleIf func(top game.Card) bool

	// HandsRevealed declares "your opponents play with their hands
	// revealed" (game.HandRevealOpponents, Telepathy) or "players play
	// with their hands revealed" (game.HandRevealEachPlayer,
	// Revelation). Not a `Static` entry, for LibraryTopVisible's reason:
	// it is a fact about players' hands, derived from the battlefield on
	// every query (game.HandRevealedLocked, ADR 0199).
	HandsRevealed game.HandRevealScope

	// RevealsChosenPlayersDraws declares "The chosen player reveals each
	// card they draw" (Booby Trap, #6238): every card the permanent's
	// chosen player draws is revealed to the table as it is drawn
	// (game.CardDef.RevealsChosenPlayersDraws). The player is the one
	// its "as this enters, choose an opponent" stored.
	RevealsChosenPlayersDraws bool

	// RevealsEveryPlayersDraws declares "Players reveal each card they
	// draw" (Sea of Sand, S8-32; game.CardDef.RevealsEveryPlayersDraws).
	RevealsEveryPlayersDraws bool

	// AttackOnlyNearestOpponentInChosenDirection declares "each player
	// may attack only the nearest opponent in the chosen direction and
	// planeswalkers controlled by that opponent" (Pramikon, Sky
	// Rampart). Pair it with ChooseLeftOrRightAsEnters, whose answer
	// names the direction; until it is answered the permanent restricts
	// nothing. Not a `Static` entry, for HandsRevealed's reason: it is a
	// rule about every player's attacks, derived from the battlefield on
	// every query (ADR 0206, game/attack_direction.go).
	AttackOnlyNearestOpponentInChosenDirection bool

	// LooksAtFaceDownCreatures declares "you may look at face-down
	// creatures your opponents control any time" (Found Footage, #5251).
	// Not a `Static` entry, for HandsRevealed's reason: it is a fact
	// about what a player may see, derived from the battlefield on every
	// frame and never stored (game/face_down_look.go). For the
	// until-end-of-turn form a resolved ability calls
	// game.LookAtFaceDownCreaturesThisTurnForEffect.
	LooksAtFaceDownCreatures bool

	// InvertsUntilEndOfTurnPumps declares "If a creature would get + some
	// amount of power or toughness until end of turn, instead it gets -
	// that amount" (Surprise, Nerd!, S9-21;
	// game.CardDef.InvertsUntilEndOfTurnPumps).
	InvertsUntilEndOfTurnPumps bool

	// PowerPerShorterCreature declares "~ gets +N/+0 for each creature on
	// the battlefield that it's taller than" (The Judge of Height, S9-21;
	// game.CardDef.PowerPerShorterCreature).
	PowerPerShorterCreature int

	// OpponentsCantRemovePoisonCounters declares "your opponents can't
	// remove poison counters" (Quest Compleated Beast, S9-21;
	// game.CardDef.OpponentsCantRemovePoisonCounters).
	OpponentsCantRemovePoisonCounters bool

	// DiscardByOpponent declares what "if a spell or ability an
	// opponent controls causes you to discard this card" does for this
	// card while it sits in a hand: game.DiscardByOpponentBattlefield
	// (Obstinate Baloth) or game.DiscardByOpponentTrigger (Sand
	// Golem). It rides the wire as CardView.discard_by_opponent so the
	// bot can price an opponent's discard (ADR 0153 §5). Declared by
	// the card's constructor, never inferred from its text.
	DiscardByOpponent game.DiscardByOpponentKind

	// DiscardByOpponentForHand is the same declaration made for every
	// card in this permanent's controller's hand while it is on the
	// battlefield: game.DiscardByOpponentLibrary on Nephalia Academy.
	DiscardByOpponentForHand game.DiscardByOpponentKind

	// UntapStep declares the printed clause "untap <these> during
	// each other player's untap step" — Seedborn Muse, Unwinding
	// Clock, Drumbellower, Bender's Waterskin, and the second half
	// of Quest for Renewal.
	//
	// This is deliberately NOT a `Triggered` entry, and the
	// distinction is the whole point of the field. Nothing about
	// this clause uses the stack: the untap step grants no priority
	// (CR 502.4), so there is no announce, no response window and
	// nothing to counter. It is a modification of the untap step's
	// TURN-BASED ACTION — CR 502.3's "the active player determines
	// which permanents they control untap" — and the permission
	// widens that set.
	//
	// Written as a trigger instead, the card fires at the following
	// upkeep, a step late, on the stack, where a tap effect in
	// response leaves the permanents tapped. Quest for Renewal
	// shipped exactly that with a caveat saying so; this field is
	// what let the caveat go.
	//
	// It is also NOT a `Static` entry, for the reason NoMaxHandSize
	// isn't: game.StaticAbility modifies a CHARACTERISTIC of an
	// object, and "these permanents untap during that step" is not
	// one — it changes what a turn-based action does, which has no
	// layer to sit in. Like NoMaxHandSize, the answer is DERIVED at
	// the moment the step asks for it, so two Seedborn Muses and one
	// of them dying need no bookkeeping at all.
	//
	// Nil for every card that does not print the clause, which is
	// nearly all of them. Issue #74.
	UntapStep []game.UntapStepPermission
	// UntapStepRestrictions declares permanents that stay tapped during
	// their controller's untap step (Mana Vault, Meekstone, and Auras).
	UntapStepRestrictions []game.UntapStepRestriction

	// ForetellOnAnyTurn is "Foretelling cards from your hand ... can be done on
	// any player's turn" (Cosmos Charger): its controller may take the foretell
	// special action during any player's turn (CR 702.143a otherwise says "during
	// your turn"). Pair it with SpecialActionCostsLess for the {1} discount.
	ForetellOnAnyTurn bool
	// CounterRemovalLocks declares "<kind> counters can't be removed
	// from <permanents>" (Fear of Sleep Paralysis, #1824). A
	// prohibition honoured at the one counter-removal choke point; see
	// game.CounterRemovalLock and ADR 0058's 2026-10-08 amendment.
	CounterRemovalLocks []game.CounterRemovalLock
	// UntapCaps declares "players can't untap more than N <kind>
	// during their untap steps" — Winter Orb, Static Orb, Winter Moon
	// (#826, CR 502.3). A ceiling, not a restriction: when more
	// permanents are eligible than the cap allows, the active player
	// is asked which ones untap. See ADR 0070 and untap_choice.go.
	UntapCaps []game.UntapCap
	// UntapOptOuts declares "you may choose not to untap this during
	// your untap step" — Rust Tick, Amber Prison (#826, CR 502.3).
	// Such a permanent joins the same prompt the caps raise, exempt
	// from the rule that untapping is otherwise mandatory.
	UntapOptOuts []game.UntapOptOut
	// UntapTypeChoices declares "each player chooses artifact,
	// creature, or land during their untap step. That player can untap
	// only permanents of the chosen type this step" (Storage Matrix,
	// #6218; game.UntapTypeChoice).
	UntapTypeChoices []game.UntapTypeChoice
	// TurnSkipOffers declares "If you would begin your turn while this
	// artifact is tapped, you may skip that turn instead. If you do,
	// untap this artifact" (Time Vault, #6226; game.TurnSkipOffer).
	TurnSkipOffers []game.TurnSkipOffer

	// DrawStep declares the printed clause "you draw a card during
	// each opponent's draw step" — Teferi, Who Slows the Sunset's
	// emblem (#1315). UntapStep's argument for why its clause is not
	// a Triggered entry applies word for word here, one turn-based
	// action over: the draw step's turn-based action is CR 504.1's
	// "the active player draws a card", and this widens who else
	// draws as PART of that action — no stack, no announce, no
	// response window. Written as a trigger, it would land a step
	// late, on the stack, answerable by a counter or a tap effect
	// that has no printed basis. See game/draw_step.go.
	//
	// Nil for every card that does not print the clause, which is
	// nearly all of them.
	DrawStep []game.DrawStepPermission

	// Completeness declares how faithfully this spec implements the
	// card as printed — the machine-readable form of the prose
	// "declared simplification" convention in docs/adding-cards.md. See
	// completeness.go for the full contract and for why the zero
	// value is CompletenessUnreviewed rather than
	// CompletenessFull.
	//
	// Set it when you add or change a card. Leaving it unset is
	// permitted and is not a failure — it publishes the card as
	// unaudited, which is true.
	// Emblem is the emblem this card's abilities create (CR 114) —
	// "You get an emblem with [ability]". Nil for every card that
	// makes none, which is nearly all of them.
	//
	// Declared once here, next to the ability that creates it; the
	// ability itself is `CreateEmblem{}.Apply(ctx)` and names
	// nothing, because the emblem it makes is this one. Register
	// files the emblem's own CardDef under game.EmblemKey(OracleID),
	// which is how its statics reach the layer pass and its triggers
	// reach the harvester. See emblem.go and ADR 0064.
	Emblem *EmblemSpec

	// MoreEmblems are the further emblems this card's abilities create,
	// for the rare card with more than one (Kaya, Ghost Haunter's −1 and
	// −2, S82 S9-20). The i-th is filed under game.EmblemVariantKey(OracleID,
	// i+2) and made by CreateEmblem{Variant: i+2}. Needs Emblem. Nil for
	// every other card.
	MoreEmblems []EmblemSpec

	// GraveyardManaValue is "Treat this card's mana value as N while it's
	// in your graveyard" (Irrefutable Evidence, S82 S9-20): every mana
	// value read of the card in a graveyard (a collect evidence total, a
	// "mana value N or less" predicate) sees N. A graveyard is always its
	// owner's (CR 404.2). Zero for every other card.
	GraveyardManaValue int

	// EntryForms are what each answer of the card's "as this creature
	// enters, it becomes your choice of a 3/3 creature, a 2/2 creature with
	// flying, ..." makes it (Primal Clay, #9427): power and toughness,
	// keywords, subtypes and granted bundles, written onto the permanent's
	// copiable values as the answer lands (CR 208.2b, 613.2a,
	// game/entry_form.go). Word is the prompt's word, asked with
	// ChooseOptionAsEnters or NoteOptionsAsEnters. Only for a clause that
	// sets power and toughness: an anchor word is not copiable. Nil for
	// every other card.
	EntryForms []game.EntryForm

	// Grants are the ability bundles this card's COPY effect can give
	// the copy — "except … it has '<ability>'" (CR 707.9a). Nil for
	// every card that grants none, which is nearly all of them.
	//
	// Declared here, next to the except clause that names one, for
	// the same reason Emblem is: the abilities are static catalog
	// data, and what the copy carries is only the bundle's Key.
	// Register files each bundle's own CardDef under
	// game.GrantKey(Key). See ability_grant.go and
	// server/internal/game/copy_grants.go.
	Grants []AbilityGrant

	// StickerSheet marks this entry as a sticker sheet's (CR 123.2, ADR
	// 0208 §5) and says what each of its ability stickers gives. A sheet
	// is not a card: nothing else on the Spec applies to it.
	StickerSheet *StickerSheetSpec

	// Purpose is what the card does, as printed amounts, declared by
	// hand for the bot like Completeness (ADR 0126 §6): the spell's
	// resolution (Night's Whisper {Draws: 2}, Harrow {Lands: 2}, Wrath
	// of God a creature sweep) or a permanent's enters effect. A modal
	// spell declares it per bullet on Modes.Options instead, and an
	// overload on its alternative cost. Nothing derives it, and the
	// engine never reads it. Zero means "not declared". See
	// game.Purpose and purpose.go.
	Purpose game.Purpose

	Completeness Completeness

	// Caveats names the printed clauses this spec does NOT model,
	// one short player-facing sentence each — "Cycling is not
	// implemented; the land can only be played." Required when
	// Completeness is CompletenessCaveats and rejected otherwise,
	// because a caveat nobody can read is the same as no caveat at
	// all.
	//
	// Write for a player deciding whether to sleeve the card, not
	// for the next engineer: the engineering reason belongs in the
	// file's doc comment, where there is room for it.
	Caveats []string
	// CaveatIsReading marks a CompletenessFull card whose one Caveats
	// sentence states the owner-adopted reading the card is built under
	// (docs/rulings/un-readings.md, S82 Q23 on #6479), not a clause the
	// engine leaves out. Every printed clause happens; the sentence tells
	// the player how text that admits two readings is read. Register
	// accepts Caveats on a Full card only with this set, and then exactly
	// one; the catalog publishes it on the card while it stays "full".
	CaveatIsReading bool
	// Battle is a battle's printed battle data — its defense and its
	// subtype (CR 310). Nil for every card that is not a battle,
	// which is nearly all of them.
	//
	// A FALLBACK, like StartingLoyalty: the printed value on
	// game.Card.StartingDefense, stamped by the deck importer from
	// Scryfall's per-face `defense`, always wins. See BattleSpec in
	// battles.go for why it is declared anyway.
	//
	// Added in S27.
	Battle *BattleSpec

	// HiddenAgenda is a conspiracy's hidden agenda (CR 702.106a): the card
	// starts the game face down in the command zone and its owner secretly
	// chooses that many card names, HiddenAgendaOneName (hidden agenda) or
	// HiddenAgendaTwoNames (double agenda, CR 702.106f). Its abilities that
	// read "the chosen name" read Card.ChosenName (and ChosenSecondName).
	// Zero for every other card. #6102, ADR 0227.
	HiddenAgenda int

	// DraftPregameExile is "Before you shuffle your deck to start the
	// game, you may reveal this card from your deck and exile ... you
	// drafted that isn't in your deck" (Arcane Savant, Caller of the
	// Untamed, Volatile Chimera; #6102): what may be exiled. The engine
	// asks a drafted player as the deal begins (game/draft_pregame.go);
	// read the cards back with game.DraftExiledWith.
	DraftPregameExile *game.DraftPregameExile

	// StartInOpeningHand is "Before drawing your hand, you may start the
	// game with this in your opening hand. If you do, draw one fewer card.
	// (Mulligans continue as normal.)" (Rift; S7-06): the owner is asked as
	// the deal begins (game/starting_deck.go).
	StartInOpeningHand bool
	// VanguardRequirement is a vanguard's printed "Requirement —" line
	// (CR 313 has none; the card's own text is the rule): a seat whose
	// starting deck does not meet it is not dealt the vanguard.
	VanguardRequirement game.VanguardRequirement
	// BeginInGraveyard is "You may begin the game with this card in your
	// graveyard. If you do, you lose N life." (Buried Ogre, S7-12): the
	// engine asks its owner before the libraries are shuffled
	// (game/un_one_offs.go).
	BeginInGraveyard *game.BeginInGraveyard

	// StartingIntensity is "Starting intensity N" (an MTG Arena mechanic;
	// S7-14, game/intensity.go): the card has an intensity, N until
	// something intensifies it. Build it with Intensity(n), since 0 is a
	// legal start. Nil for every other card.
	StartingIntensity *int

	// StartingPlayer is a face-up conspiracy's "You are the starting player.
	// If multiple players would be the starting player, one of those players
	// is chosen at random." (Power Play, #5557): its owner takes the first
	// turn, whoever the opening roll chose (CR 103.1). Zero for every other
	// card.
	StartingPlayer bool

	// Pregame is a face-up conspiracy's start-of-game rules (CR 315.5a):
	// "your starting hand size is five" (Sovereign's Realm), "draw an
	// additional hand of seven cards as the game begins" (Backup Plan),
	// "before drawing your opening hand, choose 1, 2, or 3" (Emissary's
	// Ploy). Nil for every other card. ADR 0227's 2026-11-30 amendment.
	Pregame *game.ConspiracyPregame
	// DamageCountsAsYourCommanderDamage is "All damage dealt by this
	// creature to an opponent counts as commander damage for your commander
	// (including noncombat damage and even if this isn't your commander)"
	// (The Good Gamers, S82 seam S10-20): game.CardDef's field of the same
	// name.
	DamageCountsAsYourCommanderDamage bool

	// Rank is a Rank card's start-of-game rules (S82 seam S7-21,
	// game/rank.go): "You start at 50 life", "You choose the starting
	// player", "You start the game with a Treasure token". Nil for every
	// other card.
	Rank *game.RankPregame

	// XMatters declares that everything this card does scales with
	// the announced X (CR 601.2b / 602.2b), so an announcement of
	// X=0 does nothing at all: Fireball deals no damage, Soothsaying
	// looks at no cards, Treasure Vault makes no Treasures.
	//
	// It is read by ONE rule, in `internal/legal` (the bot's legal
	// enumerator, ADR 0033 §1): a move whose whole effect is X is
	// not offered at X=0. The engine is unaffected — CR 602.2b makes
	// X=0 a legal announcement and the engine still accepts it; what
	// changes is that the enumerator stops OFFERING an action that
	// does nothing, because a free repeatable no-op is a loop the
	// game does not let run forever (CR 732.2a, #810).
	//
	// Declare it on any card whose resolution reads ctx.X(), and
	// x_matters_guard_test.go fails the build when one does not.
	// The exception it is written to allow is a card with a fixed
	// RIDER — an effect that happens whatever X is — which should
	// leave this unset and say so in its doc comment, because for
	// such a card X=0 is a real move. No card in the catalog is that
	// shape today.
	//
	// Card-level rather than per-ability on purpose: the rule only
	// fires for a cost that actually carries an {X} slot, so the
	// abilities of a card that has both (Soothsaying's {3}{U}{U}
	// shuffle and its {X} look) are never confused by one flag.
	XMatters bool

	// XCeiling is the spell's printed "X can't be greater than
	// <count>" — Winter's Chill's "the number of snow lands you
	// control", Open the Way's "the number of players in the game"
	// (#2581, CR 107.3a, 601.2b). The count is read once, as X is
	// announced: the cast is refused above it, the legal-move
	// enumerator never offers more, and the client's X picker stops
	// at it. A count that changes once the spell is cast changes
	// nothing about its X. See game/x_ceiling.go, and the declared
	// ceilings in x_ceiling.go here. Spells only; nil for nearly every
	// card.
	XCeiling *game.XCeiling

	// DefinedX is a spell's X that its text defines as a count in one
	// opponent's zone (#5458, S82, CR 107.3c): Spoils of War's "X is the
	// number of artifact and/or creature cards in an opponent's graveyard
	// as you cast this spell". The announced X must be one of the
	// per-opponent counts (game/defined_cost_values.go). Build it with
	// XIsAnOpponentsGraveyardCount. Spells only; nil for nearly every card.
	DefinedX *game.DefinedX

	// XFloor is the spell's printed "X can't be 0" (Ertai's Meddling, CR
	// 107.3a, 601.2b): the cast is refused below it. Zero is no floor; a
	// negative one panics at Register. Spells only: an activated ability's
	// floor is Cost.MinX. S82 OLD batch 759.
	XFloor int

	// Discovers declares that the card's text discovers (CR 701.57, ADR
	// 0099) — that some effect of the card calls Discover or DiscoverN.
	// Nothing in the engine reads it: discover is an instruction inside
	// a closure, and a closure cannot be asked what it does. It is for
	// cards/coverage, which reads it to fail the build on a caveat that
	// still says a discover "isn't implemented" after the card has
	// grown one. discover_guard_test.go holds the declaration and the
	// source to each other in both directions.
	Discovers bool
}

// ActivatedAbility is one activated ability on a permanent. Mirrors
// game.ActivatedAbilityShape; the wire hook converts. Added in S21
// sub-PR 2.
type ActivatedAbility struct {
	Label string
	// Keyword marks the row as part of a keyword ability (S82 GAP12):
	// see game.ActivatedAbilityShape.Keyword.
	Keyword string
	// DividesSacrificedKeywords is "Distribute the sacrificed creature's
	// keyword abilities among … target creatures" (S82 GAP12): see
	// game.ActivatedAbilityShape.DividesSacrificedKeywords.
	DividesSacrificedKeywords bool
	Cost                      game.AbilityCost
	Targets                   *game.TargetSpec
	// Modes is the CR 700.2 mode clause of a modal activated ability
	// ("{4}, {T}: Choose one —"). The same game.ModeSpec a modal
	// spell declares in Spec.Modes, built with the same ChooseOne /
	// ChooseN constructors (#764, ADR 0065 §3). Modes and targets are
	// announced together at activation (CR 602.2b); each chosen
	// bullet's ModeOption.Effect runs at resolution in announce
	// order. Declare the target clause on the OPTION, not here.
	Modes        *game.ModeSpec
	SorcerySpeed bool
	// SplitSecond is "This can't be responded to" (S11-13, CR 702.61a
	// read for an ability): see game.ActivatedAbilityShape.SplitSecond.
	SplitSecond bool
	// Zones is the set of zones this ability functions from
	// (CR 113.6). Nil — nearly every ability — means the
	// battlefield. Cycling declares ZoneHand; a graveyard activation
	// (Reassembling Skeleton) will declare ZoneGraveyard. Build the
	// entry with Cycling / Typecycling rather than setting this by
	// hand. See game.ActivatedAbilityShape.Zones and ADR 0062. A
	// spell's ability that works while it is on the stack declares
	// ZoneStack (Lightning Storm; ADR 0106 §1 amendment 2026-10-16).
	Zones []game.ZoneKind
	// Cycling marks the card's cycling ability (CR 702.29a), so
	// activating it emits EventCycle. Set by the Cycling /
	// Typecycling constructors; no card file sets it directly.
	Cycling bool
	// Unearth marks the CR 702.84a unearth ability, so "the unearth cost
	// of the first unearth ability you activate each turn" (Highway
	// Reaver, S82 GAP11 seam S11-03) can find it. Set by Unearth and
	// UnearthPaying; no card file sets it directly.
	Unearth bool
	// Equip marks the CR 702.6 equip ability, so a card that speaks
	// ABOUT equip abilities can find them — Leonin Shikari's "you
	// may activate equip abilities any time you could cast an
	// instant" (#1208). Set by EquipAbility; no card file sets it
	// directly, exactly as none sets Cycling.
	Equip bool
	// Reconfigure marks both CR 702.151a reconfigure abilities (#2639).
	// Set by the Reconfigure constructors (reconfigure.go); no card file
	// sets it directly. See game.ActivatedAbilityShape.Reconfigure.
	Reconfigure bool
	// UntapSelf marks a row whose whole effect is untapping its own
	// source (Basalt and Grim Monolith, #2500). Bot data: the engine
	// never reads it. See game.ActivatedAbility.UntapSelf.
	UntapSelf bool
	// Condition is the "Activate only if …" / "Activate only during
	// your turn" gate (CR 602.1b, #743). Same contract and helpers as
	// ManaAbility.Condition — see game.ActivatedAbilityShape.Condition
	// and activation_conditions.go. Nil means no condition.
	Condition func(g *game.Game, controller, source uuid.UUID) bool
	// ActiveWhen is the CR 716 / 719 / 721 designation gate (ADR
	// 0071): this ability exists only while the permanent is at that
	// level, is solved, or has that many charge counters. Build it
	// with Level / Solved / AtChargeCounters in designations.go. The
	// zero value is "no gate", which is every ability in the catalog
	// but a handful.
	//
	// Distinct from Condition: a Condition greys an ability the
	// permanent HAS, a gate means it is not there at all.
	ActiveWhen game.Designation
	// Exhaust marks an exhaust ability — "Exhaust — {4}: Earthbend 4.
	// (Activate each exhaust ability only once.)" One bit, no card
	// logic: the engine keys the record by (object, this ability's
	// Label) and refuses a second activation itself. See
	// game.ActivatedAbilityShape.Exhaust and ADR 0020's exhaust
	// addendum (#1181).
	//
	// ManaAbility deliberately has no twin of this field: the mana
	// path does not write the activation record, so the combination
	// is unspellable rather than silently ignored.
	Exhaust bool
	// Boast marks a boast ability — "Boast — {1}{R}: … (Activate only
	// if this creature attacked this turn and only once each turn.)"
	// (CR 702.142a, #2697). One bit, no card logic: the engine reads the
	// attack record and the activation tally itself (game.Game.BoastBlockLocked).
	// Set it through the Boast constructor (boast.go), which also
	// writes the label, so a card file never spells the keyword by hand.
	Boast bool
	// PowerUp marks a power-up ability — "Power-up — {4}{W}: … (Activate
	// each power-up ability only once. Reduce the cost by its mana cost
	// if it entered this turn.)" (CR 702.193a, #4527). One bit, no card
	// logic: the engine reads the activation record and prices the
	// reduction itself (game/power_up.go). Set it through the PowerUp
	// constructor (power_up.go), which also writes the label.
	PowerUp bool
	// ClassLevel marks a Class's "{cost}: Level N" ability (CR 716.2a). Set
	// by LevelUp and by no card file: it names the ability for the spend
	// restriction "only to gain a Class level" (game.ManaRestrictClassLevel).
	ClassLevel bool
	// ClassLevelTo is the level a ClassLevel ability reaches (#7080).
	// Set by LevelUp beside ClassLevel and by no card file.
	ClassLevelTo int
	// LevelStatic is what a static the level turns on does (#7080). Set
	// by LevelUpWithStatic and by no card file.
	LevelStatic game.Purpose
	// Ninjutsu marks a ninjutsu or commander ninjutsu ability (CR
	// 702.49a, 702.49d; #5672). It gates nothing; it names the keyword
	// for a cost modifier that prices "ninjutsu abilities"
	// (ANinjutsuAbilityCost, Silver-Fur Master). Set it through the
	// Ninjutsu and CommanderNinjutsu constructors (ninjutsu.go), which
	// also write the label.
	Ninjutsu bool

	// WhileSearchingLibrary is "Activate only while searching your
	// library" (S10-17: library ninjutsu, game.ActivatedAbility's field of
	// the same name). Set it through LibraryNinjutsu (ninjutsu.go), with
	// Zones naming the library.
	WhileSearchingLibrary bool

	// AnyTime is "Activate anywhere, anytime." (_____, S82 GAP12) and owner
	// answer Q34's window for Stroopwafel Cafe's Food ability
	// (game.ActivatedAbility's field of the same name): the row needs no
	// priority. "Anywhere" is Zones.
	AnyTime bool

	// CommanderTax is "the commander tax applies" on an ability that
	// works from the command zone (S8-15): fixed commander ninjutsu. Set
	// it through FixedCommanderNinjutsu (ninjutsu.go).
	CommanderTax bool
	// OnlyOnce is the printed "Activate only once." on an ability that
	// is not an exhaust ability (CR 602.5b, #5221): Possessed Goat,
	// Haunted Screen. One bit, no card logic: the engine reads the
	// per-object activation record exhaust reads and refuses a second
	// activation itself (game.Game.OnlyOnceSpent). Never Exhaust: true
	// for these, which would wake "whenever you activate an exhaust
	// ability". Register panics when the label prints the clause without
	// the bit, or the bit without the clause.
	OnlyOnce bool
	// CostModifiers is the ability's OWN cost clause — "This ability
	// costs {1} less to activate for each legendary creature you
	// control" (the channel lands), "…for each color of the creature
	// it targets" (Dragonfire Blade). #1296, ADR 0020 amendment
	// 2026-09-24. Build it with the ordinary constructors
	// (CostsLessEach, CostsLessIfItTargets) or the target-reading
	// CostsLessForTheCardItTargets; the SLOT is what makes it price
	// this ability and nothing else, exactly as Spec.SelfCostModifiers
	// does for a spell. See game.ActivatedAbilityShape.CostModifiers.
	CostModifiers []game.CostModifier
	// Uncopyable is the ability's printed "This ability can't be
	// copied" (Gogo, Master of Mimicry). The activation carries it
	// onto the stack item and every ability copy — Lithoform Engine,
	// Strionic Resonator, Rings of Brighthearth, another Gogo —
	// refuses it. It narrows nothing: the item stays a legal target
	// for a copy clause (the copy just isn't made) and for Stifle.
	// See game.ActivatedAbilityShape.Uncopyable (#1574).
	Uncopyable bool
	// AnyPlayer is the ability's printed "Any player may activate this
	// ability" (CR 602.2, CR 602.1b; ADR 0106 §1, #1793). "You" in the
	// effect is then whoever activated it (CR 109.5) — Context.Controller
	// — and "this permanent's controller" is Context.SourcePermanent()'s.
	// Register refuses it beside a {T}, loyalty, crew or sacrifice-this
	// component and on an ability with a zone other than the battlefield
	// or the stack (Lightning Storm, #1865). See
	// game.ActivatedAbilityShape.AnyPlayer.
	AnyPlayer bool
	// OpponentsOnly is "Only your opponents may activate this ability"
	// (Clergy of the Holy Nimbus); OwnerOnly is "Only this creature's
	// owner may activate this ability" (Personal Incarnation). The
	// activator is "you" in the effect. Register refuses them beside each
	// other or AnyPlayer, with the components and zones AnyPlayer refuses,
	// and with a Purpose (the bot never reads one on these rows). See
	// game.ActivatedAbilityShape.OpponentsOnly.
	OpponentsOnly bool
	OwnerOnly     bool
	// GrantorOnly is "Only you may activate this ability" on a row of an
	// AbilityGrant bundle (Martyrdom): the only activator is the "you" of
	// the effect that granted the row, whoever controls the creature now.
	// Register refuses it outside a bundle and beside the other named
	// activators. See game.ActivatedAbilityShape.GrantorOnly.
	GrantorOnly bool
	// DefendingPlayerOnly is "Only the player this creature is attacking
	// may activate this ability" (Capricopian, #6170): the only activator
	// is the player the source is attacking right now. Register refuses it
	// beside the other named activators, with the components and zones
	// AnyPlayer refuses, and with a Purpose. See
	// game.ActivatedAbilityShape.DefendingPlayerOnly.
	DefendingPlayerOnly bool
	// EnchantedControllerOnly is "Only the controller of the enchanted
	// creature may activate this ability" (Merseine; #5458, S82): the only
	// activator is the controller of the permanent the source is attached
	// to. Register refuses it beside the other named activators, with the
	// components AnyPlayer refuses, and with a Purpose. See
	// game.ActivatedAbilityShape.EnchantedControllerOnly.
	EnchantedControllerOnly bool
	// Purpose is what the ability does, as printed amounts, for the bot
	// (ADR 0126 §6): a loot's {Draws: 1, Discards: 1}, a sweep. On an
	// AnyPlayer row it is also what the row buys an activator who does
	// NOT control its source (ADR 0106 §1 decision 8, owner decision 2):
	// leave it zero there unless the printed effect is plainly worth it
	// to that player, because a row with no purpose is never chosen by a
	// bot reaching across the table. ControllerLosesLife on an AnyPlayer
	// row is the source's controller's life; on any other row, the life
	// one activation loses its activator (#10344). See game.Purpose and
	// purpose.go.
	Purpose game.Purpose
	// May is the ability's resolution-time "you may" when its WHOLE
	// effect is optional ("Boast — {1}: You may have Arni's base power
	// become …"). The question is asked as the ability resolves and
	// "yes" runs Effect, by the machinery an optional trigger uses (ADR
	// 0197 §10, #2731); a standing answer (ADR 0127) works on it. Nil
	// for every other ability. A "you may" partway through an effect
	// ("Mill two cards. Then you may sacrifice this land") is a
	// MayChoice inside Effect instead. See game.ActivatedAbilityShape.
	// MayQuestion and may_at_resolution.go.
	May    *MayAtResolution
	Effect func(g *game.Game, item *game.StackItem) error
}

// ManaAbility is one mana-producing activated ability on a permanent.
// Cost expresses what the controller pays to activate (today: tap +
// optional sacrifice; future: pay-life, sub-mana). Produced is the
// mana the ability adds to the controller's pool; uses the same
// brace-notation grammar the Scryfall mana_cost field does, plus a
// pipe (`|`) inside a single brace pair to mean "controller picks
// one of these colors" — Birds of Paradise prints `"{W|U|B|R|G}"`.
// Label is the menu copy the client renders ("Add {C}{C}",
// "Add one mana of any color"); empty falls back to a generated
// label.
type ManaAbility struct {
	// Keyword marks the row as part of a keyword ability (S82 GAP12):
	// see game.ManaAbilityShape.Keyword.
	Keyword  string
	Cost     ManaAbilityCost
	Produced string
	Label    string

	// StationNumber is the {N+} station symbol the ability is printed
	// behind (CR 721.2a), the data game.HighestStationNumber reads; its
	// Condition is the gate itself (ManaAtChargeCounters). S11-14.
	StationNumber int

	// GainLifeX is "You gain X life" after the mana, X the X the
	// activation announced (#6125, Springjack Pasture). Needs an X in the
	// cost (Register refuses it otherwise); see
	// game.ManaAbilityShape.RiderGainLifeX.
	GainLifeX bool

	// Answers is what the ability can do in response (ADR 0142 §2):
	// game.AnswerSacOutlet for a creature sacrifice outlet (Ashnod's
	// Altar's "Sacrifice a creature: Add {C}{C}"), game.AnswerValue for
	// one that answers nothing. Nothing else is allowed here. Zero is
	// "not declared", and smart autopass then reads the sacrifice cost.
	// Register refuses a creature-sacrifice cost declared without
	// AnswerSacOutlet. See docs/adding-cards.md, "Declaring what an
	// ability answers".
	Answers game.Answers

	// Zones is the CR 113.6 dimension: the zones this mana ability
	// functions from (#1228). Nil means the battlefield and nowhere
	// else, which is every mana ability in the catalog but the two
	// Spirit Guides.
	//
	// `ActivatedAbility.Zones`' sibling (#660) and
	// `TriggeredAbility.Zones`' (#922) and `StaticAbility.Zones`'
	// (#1221). Build one with ExileFromHandForMana rather than by
	// hand — the zone, the exile cost and the label travel together
	// and a declaration missing any of them is refused at boot.
	//
	// Only the hand, the graveyard and, for a face-up plane, the command
	// zone are supported (game.supportedManaAbilityZones, S10-06);
	// Register refuses the rest, because a zone no consumer walks is
	// a mana ability the engine would silently never offer.
	Zones []game.ZoneKind

	// Exhaust marks an exhaust mana ability — "Exhaust — {G}, {T}:
	// Add three mana of any one color. (Activate each exhaust ability
	// only once.)" (#1183). The twin of ActivatedAbility.Exhaust, and
	// one declarative bit for the same reason: the keyword IS the
	// rule, and a card that wrote its own "have I done this yet"
	// check would be writing a rule the engine enforces in five
	// places anyway.
	//
	// Loot, the Pathfinder is the one printed card that wants it, and
	// prints exhaust three times — once here and twice on ordinary
	// activated abilities, which is exactly why the record is keyed by
	// the ability's LABEL and not by the permanent.
	//
	// Register enforces the same two rules it enforces on the
	// activated list, ACROSS BOTH LISTS: the label must print the
	// keyword (and a label that prints it must set the bit), and no
	// two exhaust abilities on one card may share a label — they would
	// share one use.
	//
	// See game.ManaAbilityShape.Exhaust and ADR 0020's exhaust
	// addendum.
	Exhaust bool

	// OncePerTurn is "Activate only once each turn" on a mana ability
	// (Vivi Ornitier, Ramos, Dragon Engine). One declarative bit, not a
	// Condition, for the reason Exhaust is one: the engine enforces it
	// — Register folds the gate into the built ability's Condition, so
	// the click path, the enumerator, the view and the auto-tapper all
	// refuse a second activation this turn — and the auto-tapper can
	// READ it, which it cannot do to a closure (#1621).
	//
	// The count is per OBJECT and per LABEL (the activation record,
	// game/activation_tally.go): a flickered permanent is a new object
	// with a fresh use (CR 400.7), and a card with two such abilities
	// counts each on its own. Register refuses a blank label.
	//
	// What the bit buys: an ability that costs its source NOTHING —
	// Vivi's "{0}" — is plannable by the auto-tapper only when it sets
	// this, and then only as the last-resort tier, after every land,
	// every Treasure and every card in hand (ADR 0011, amendment
	// 2026-09-30). Keep any other "activate only …" clause in
	// Condition beside it: Vivi is
	// `OncePerTurn: true, Condition: DuringYourTurn()`.
	OncePerTurn bool

	// SourceBecomesProducedColor is "This creature becomes that color
	// until end of turn" after an "Add one mana of any color" clause
	// (Foraging Wickermaw). Data, not a Rider: the colour is known only
	// once the controller picks it, which can be after the Rider has
	// run, so the engine applies it there
	// (game.ManaAbilityShape.SourceBecomesProducedColor).
	SourceBecomesProducedColor bool

	// UnlessAnyPlayerPays is "Add one mana of that color unless any player
	// pays <cost>" (Rhystic Cave): game.ManaAbilityShape.UnlessAnyPlayerPays.
	// Declare it with Condition: OnlyAsAnInstant(), the printed "Activate
	// only as an instant" every such card carries: the offer may pause only
	// while the controller holds priority, never mid-payment.
	UnlessAnyPlayerPays string

	// AnyPlayer is the mana ability's printed "Any player may activate
	// this ability" (CR 602.2, CR 602.1b; ADR 0106 §1 amendment
	// 2026-10-16, #1864) — Mana Cache's "Remove a charge counter from
	// this enchantment: Add {C}. Any player may activate this ability
	// but only during their turn before the end step."
	//
	// Nothing else to write: the activator pays the cost (CR 602.1a),
	// the mana goes to the activator's pool (CR 106.4), and Condition's
	// `controller` argument is the activator, so "their turn" is
	// IsYourTurn(g, controller). The engine asks game.MayActivateMana.
	// Register refuses it beside a {T}, sacrifice-this, exert,
	// put-a-counter or exile-this component and off the battlefield —
	// the limits ActivatedAbility.AnyPlayer has, and no printed
	// any-player mana ability has one. The auto-tapper never plans
	// another player's any-player row; that player activates it from
	// the board.
	AnyPlayer bool

	// ChosenPlayerAdds is "Choose a player. That player adds one mana of
	// any color they choose." (Spectral Searchlight, #6101): the
	// activator names a player, and that player picks the colour of
	// Produced and gets the mana. A printed Produced with nothing to pick
	// ("That player adds {G}{G}{G}", Valleymaker; "A player of your
	// choice adds {C}", Victory Chimes) goes to that player with no
	// prompt. See game.ManaAbilityShape.ChosenPlayerAdds.
	ChosenPlayerAdds bool

	// Rider is everything the oracle text says AFTER the "Add …"
	// clause, as one callback: the painland cycle's "This land deals
	// 1 damage to you", Ancient Tomb's "deals 2 damage to you". It
	// runs immediately after the produced mana lands in the pool,
	// inside the same atomic mana-ability resolution (CR 605.3b).
	//
	// The commonest rider, "This land deals N damage to you", is
	// declared with PainToYou below instead, which builds this
	// callback AND tells the auto-tapper what it costs. A hand-written
	// Rider is opaque to the planner, so a source that carries one is
	// never auto-tapped (#2392).
	//
	// A rider is NOT a cost: it happens whether or not the player
	// could "afford" it, and a source with a damage rider stays
	// activatable at 1 life. Use ManaAbilityCost.Life for a real
	// cost ("{T}, Pay 1 life:").
	//
	// Runs under the resolution write lock — *ForEffect helpers
	// only, never a public locking mutator.
	//
	// Added in the S22 mana-ability-rider pass.
	Rider func(g *game.Game, controller, source uuid.UUID) error

	// PainToYou is the painland rider declared as data: "This land
	// deals N damage to you" after the "Add …" clause (the painlands,
	// the Talismans' coloured half, Ancient Tomb, Grand Coliseum).
	// Register builds the Rider from it with PainRider(n), so the
	// damage is dealt exactly as a hand-written PainRider dealt it,
	// and the built ability also carries the number
	// (game.ManaAbilityShape.RiderSelfDamage) so the auto-tapper can
	// price the source and plan it (#2392). Set this or Rider, never
	// both; Register refuses the pair.
	PainToYou int

	// GainLife is the other rider declared as data: "You gain N life"
	// after the "Add …" clause (The Great Henge, Pristine Talisman).
	// Register builds the Rider from it with GainLifeRider(n), and the
	// built ability carries the number
	// (game.ManaAbilityShape.RiderSelfLifeGain) so the auto-tapper
	// plans the source and the move list counts its mana (#4185): a
	// mana ability that also gains life is still a mana ability
	// (CR 605.1a). Set this, PainToYou or Rider, never two of them;
	// Register refuses the pair.
	GainLife int

	// OpponentsGainLife is "Each opponent gains N life" after the "Add …"
	// clause, declared as data (Grove of the Burnwillows' coloured half).
	// Register builds the Rider with EachOpponentGainsLifeRider(n), and the
	// built ability carries the number
	// (game.ManaAbilityShape.RiderOpponentLifeGain) so the auto-tapper
	// plans the source and the move list counts its mana (#4189). It acts
	// on other players, so the planner reaches for it only after the
	// sources that do not (tapSource.Table). Set one of Rider, PainToYou,
	// GainLife or OpponentsGainLife; Register refuses two.
	OpponentsGainLife int

	// SacrificeWhenOutOf is "If there are no <kind> counters on this land,
	// sacrifice it" after the "Add …" clause, declared as data: the counter
	// kind the row's cost removes ("depletion" for the Mercadian Masques
	// depletion lands, "mining" for Gemstone Mine). Register builds the
	// Rider with SacrificeWhenOutOfRider(kind), and the built ability
	// carries the kind (game.ManaAbilityShape.RiderSacrificeWhenOutOf) so
	// the auto-tapper plans the source, as its last resort, and the move
	// list counts its mana (#8134). Set one of Rider, PainToYou, GainLife,
	// OpponentsGainLife or this; Register refuses two.
	SacrificeWhenOutOf string

	// PingOpponentsTrigger is a TRIGGERED ability printed beside this mana
	// ability: "this creature deals N damage to each opponent", fired by
	// activating this row. Two printed shapes say it: Zhur-Taa Druid's
	// "Whenever you tap this creature for mana, it deals 1 damage to each
	// opponent" and Rubble Rouser's reflexive "When you do, this creature
	// deals 1 damage to each opponent" (CR 603.12).
	//
	// It is NOT a rider, and that is the whole of #4928. CR 605.1b makes
	// a triggered ability a mana ability only if "it could add mana to a
	// player's mana pool when it resolves"; damage cannot, so this is an
	// ordinary triggered ability. The mana still lands at once (CR 605.3b:
	// the activated ability "resolves immediately after it is
	// activated"), and the damage goes on the stack the next time a
	// player would receive priority (CR 603.3), where it can be responded
	// to and countered.
	//
	// Register grows a catalog Triggered row from it (manaActivationPing):
	// it watches game.EventManaAbilityActivated for THIS row — the source,
	// its label and its activator as "you" — so tapping the creature to
	// attack, to crew, or by an opponent's Icy Manipulator triggers
	// nothing, as printed. The row is stamped like any other (ADR 0041
	// P9), so a table with the damage waiting on the stack restores.
	//
	// The number also reaches the auto-tapper as
	// game.ManaAbilityShape.TriggerOpponentDamage, so the planner still
	// taps the source and the move list counts its mana, in the last tier
	// with the sources that act on the table (tapSource.Table, #4189).
	// A card's own mana ability only: a granted bundle has no Triggered
	// row to grow, and Register refuses the field there.
	PingOpponentsTrigger int

	// TriggerActsOnOpponent declares a TRIGGERED ability the card writes
	// itself in Spec.Triggered, which activating this row fires and which
	// gives an opponent something: Forbidden Orchard's "Whenever you tap
	// Forbidden Orchard for mana, target opponent creates a 1/1 colorless
	// Spirit creature token" (#8432). PingOpponentsTrigger is the same
	// declaration for the damage shape it can grow itself; this one only
	// declares, and the card keeps its own Triggered row.
	//
	// It reaches the auto-tapper as
	// game.ManaAbilityShape.TriggerActsOnOpponent, so the planner still
	// taps the source and the move list counts its mana (CR 605.1a), in
	// the last tier with the sources that act on the table
	// (tapSource.Table, #4189). Ordering only: the trigger fires as
	// printed (CR 603.2) on the tap the executor makes.
	TriggerActsOnOpponent bool

	// PreRider is Rider's mirror image: everything the oracle text
	// says BEFORE the "Add …" clause, run once the cost is paid and
	// BEFORE Produced / ProducedFunc / ProducedForPaid is evaluated —
	// Empowered Autogenerator's "Put a charge counter on this
	// artifact. Add X mana of any one color, where X is the number of
	// charge counters on this artifact." Without it, X is a guess at
	// what the counter placement is about to do rather than a read of
	// what it did (#1370).
	//
	// A card declares Rider or PreRider for a given clause, never
	// both — whichever the printed sentence's own word order needs.
	//
	// Same locking contract as Rider. A mutation this makes that
	// ProducedFunc then reads back — a counter placement — MUST go
	// through a mustSettleNow entry point
	// (game.AddCounterMustSettleNowForEffect), because CR 605.3b's
	// mana ability resolution has no priority window for a CR 616
	// ordering prompt (two counter doublers) to occupy.
	//
	// Nil for every mana ability but Empowered Autogenerator today.
	//
	// Added in the #1370 fix.
	// Random is an output decided by a die or a coin (S8-06,
	// game.ManaRandom): Jack-in-the-Mox, Mana Screw. Produced is then
	// ignored. A called coin asks a question, so its row must also be
	// OnlyAsAnInstant.
	Random *game.ManaRandom

	PreRider func(g *game.Game, controller, source uuid.UUID) error

	// NarrowToCommanderIdentity intersects a pipe-syntax Produced
	// string ("{W|U|B|R|G}") with the controller's commander colour
	// identity before the colour pick is offered.
	//
	// Set it ONLY when the printed text says "any color in your
	// commander's color identity" — Command Tower, Arcane Signet,
	// Commander's Sphere, Path of Ancestry.
	// TestNarrowToCommanderIdentityMatchesOracleText holds the
	// catalog to exactly that. Every other pipe — Birds of Paradise,
	// Treasure, City of Brass, the painland and guildgate duals —
	// leaves it off and offers its printed width, with the
	// commander's identity listed first (owner decision 2026-09-17).
	//
	// CR 903.4f (#844): a narrowing ability adds NO mana for a
	// controller with no commander, or a colourless one — the
	// intersection is empty, no pick is offered, and nothing
	// enumerates the activation.
	//
	// Replaced IgnoreCommanderIdentity (S22), its inverse, when the
	// default flipped from narrowing to ordering.
	NarrowToCommanderIdentity bool

	// ProducedFunc computes Produced at activation time instead of
	// declaring it. Two card families need it and they are the same
	// mechanism (#352 sub-gaps 3 and 4):
	//
	//   - A colour or set read directly off the board: Mox Amber
	//     ("one mana of any color among legendary creatures and
	//     planeswalkers you control"). Return a pipe string —
	//     "{W|U|G}".
	//   - SCALED amounts: Cabal Coffers ("{B} for each Swamp you
	//     control"), Gaea's Cradle. Return the slot repeated —
	//     "{B}{B}{B}".
	//
	// Exotic Orchard, Reflecting Pool and Fellwar Stone — the DERIVED
	// colours family, "a land could produce" — do NOT use this slot;
	// see DerivedMatch below.
	//
	// Wins over Produced when non-nil. Returning "" adds no mana,
	// which is the printed behaviour when the derivation finds
	// nothing — Exotic Orchard on an empty opposing board, Gaea's
	// Cradle with no creatures. The source still taps.
	//
	// READ-ONLY, and it runs under g.mu: ActivateManaAbility holds
	// the write lock and the auto-tapper holds the read lock. Read
	// g.Battlefield and the *ForEffect accessors; a public locking
	// mutator deadlocks. Build one with ProducedFromLands,
	// ProducedRepeated or a sibling in mana_derivation.go rather
	// than by hand.
	ProducedFunc func(g *game.Game, controller, source uuid.UUID) string

	// ProducedReadsBoard declares that ProducedFunc (or ProducedAmount)
	// reads its controller's board and not the source itself: the Tron
	// lands' "add {C}{C}{C} instead if you control an Urza's Mine and an
	// Urza's Power-Plant" (#7249). The view may then ask it about a card
	// that is not on the battlefield, as a search option, and send what
	// it would add on entering beside the row (ManaAbilityView
	// produces_now). A function that reads the source's power, counters
	// or chosen colour must leave it false: off the battlefield the
	// source has none of those yet.
	ProducedReadsBoard bool

	// ProducedAmount is ProducedFunc for a count-driven output (#3042):
	// it returns the slot and the count as data (game.ManaAmount), so a
	// large count never becomes a string. Build one with
	// ProducedPerPermanent, ProducedOneColor, ProducedPerCounterOnThis,
	// ProducedChosenColorAmount, ProducedAnyCombinationOfColors or
	// ManaOf. Wins over ProducedFunc; declare one or the other, never
	// both (Register panics). Mixed or fixed output keeps ProducedFunc.
	// Same read-only-under-g.mu contract.
	ProducedAmount func(g *game.Game, controller, source uuid.UUID) game.ManaAmount

	// ProducedForPaid computes Produced from what the cost actually
	// PAID, for an ability whose printed text derives its output
	// from the payment rather than from the board (#789):
	//
	//	Mage-Ring Network  "Add {C} for each storage counter removed
	//	                    this way"  →  ProducedPerCounterRemoved("C")
	//
	// Wins over ProducedFunc, which wins over Produced. It is handed
	// the same game.PaidCost a stack item carries — a mana ability
	// has no stack item (CR 605.3b), so the record lives only for the
	// length of the activation.
	//
	// Same read-only-under-the-lock contract as ProducedFunc. CR
	// 106.7's "could produce" reader evaluates it with the largest
	// payment the source could make right now, so a Network with
	// three counters could produce {C} and one with none could not.
	//
	// The result is a game.ManaOutput (#3112): text, or a ManaAmount for
	// a count-driven output, which the engine caps before it allocates.
	ProducedForPaid func(g *game.Game, controller, source uuid.UUID, paid game.PaidCost) game.ManaOutput

	// DerivesFromOtherSources marks an ability that asks OTHER
	// permanents what THEY could produce — Exotic Orchard, Reflecting
	// Pool, Fellwar Stone, and nothing else in the catalog. Such an
	// ability declares DerivedMatch (below) instead of ProducedFunc.
	//
	// A declaration rather than something inferred, because the
	// alternative is a re-entrancy counter on a snapshotted struct.
	//
	// Pair it with DerivedMatch and nothing else;
	// TestDerivedManaAbilitiesDeclareTheGuard holds the catalog to
	// that in both directions.
	//
	// Added in S44 (#782).
	DerivesFromOtherSources bool

	// DerivedMatch computes CR 106.7's "could produce" derivation
	// directly, for exactly the three abilities DerivesFromOtherSources
	// marks (#1323). ProducedFunc cannot do this itself: the
	// derivation is recursive whenever the source it asks about is
	// ITSELF derived (Fellwar Stone asking an opposing Exotic
	// Orchard), and answering that correctly — a one-way chain
	// resolves, two copy-mana lands facing each other do not recurse
	// forever (CR 106.7's own closing sentence, not "106.6b" — that
	// number does not exist in the pinned edition) — needs the
	// ancestor path threaded the whole way down, which ProducedFunc's
	// fixed three-argument shape has no room for. This is a plain
	// predicate instead — "candidate is a land an opponent controls"
	// (Exotic Orchard, Fellwar Stone), "candidate is a land you
	// control" (Reflecting Pool) — and game.ProducibleManaLocked walks
	// the battlefield and recurses itself, in the game package, where
	// the ancestor path is an ordinary parameter.
	//
	// Wins over ProducedFunc for BOTH the CR 106.7 reader and a real
	// activation, so the two can never compute a different answer for
	// the same board. Build one with DerivedFromOpponentLands /
	// DerivedFromOwnLands in mana_derivation.go rather than by hand.
	DerivedMatch func(g *game.Game, candidate game.Card, controller uuid.UUID) bool

	// DerivedColorsOnly drops {C} from a DerivedMatch union: "any
	// COLOR that a land an opponent controls could produce" (Exotic
	// Orchard, Fellwar Stone) cannot make colorless mana (CR 105.1);
	// "any TYPE that a land you control could produce" (Reflecting
	// Pool) can.
	DerivedColorsOnly bool

	// Condition gates activation — "Activate only if you control
	// five or more lands" (Temple of the False God), "…three or
	// more artifacts" (Mox Opal). Checked before any cost is
	// validated, so a failed gate taps nothing and spends nothing
	// (CR 602.5). Same read-only-under-the-lock contract as
	// ProducedFunc.
	//
	// Added in the S32 mana-pipeline pass (#352 sub-gap 5).
	Condition func(g *game.Game, controller, source uuid.UUID) bool

	// Restrictions are the "spend this mana only on …" tags stamped
	// onto every token this ability produces — Ancient Ziggurat,
	// Eldrazi Temple, Shrine of the Forsaken Gods, the coloured half
	// of Delighted Halfling. Build them with the game package's
	// ManaRestrict* constructors; the spend-time matcher lives in
	// game/mana_restriction.go.
	//
	// All tags must hold for the token to be spendable (AND), and an
	// unknown tag denies. A restricted ability drops out of auto-tap
	// planning — see autoTapAbilityFor.
	//
	// Declaring this WITHOUT the engine honouring it would ship
	// every card in the group stronger than printed, which is the
	// #259 rule; the two halves landed together in #352.
	Restrictions []string

	// RestrictionsFunc computes Restrictions at activation time, for
	// an ability whose restriction names a CHOSEN thing rather than a
	// printed one — Cavern of Souls' "spend this mana only to cast a
	// creature spell of the chosen type". Wins over Restrictions when
	// non-nil.
	//
	// Returning nil produces unrestricted mana. A card that cannot
	// compute its restriction yet must return an impossible tag
	// instead, so the mana is unspendable rather than free: weaker
	// than printed is acceptable, stronger is not. Added in S26.
	RestrictionsFunc func(g *game.Game, controller, source uuid.UUID) []string

	// SpendRiders are what this ability's mana does WHEN IT IS SPENT
	// (#1547): "and that spell can't be countered" (Cavern of Souls),
	// "if that mana is spent on a creature spell, it gains haste" (Hall
	// of the Bandit Lord), "when that mana is spent to cast a red instant
	// or sorcery spell, copy that spell" (Pyromancer's Goggles). Build
	// them with the constructors in mana_spend_rider.go —
	// SpentSpellCantBeCountered, SpentCreatureGainsHaste,
	// SpentEntersWithCounters, WhenManaSpent — never by hand: the
	// trigger constructor is also what registers the effect.
	//
	// Not a restriction. A rider decides nothing about where the mana
	// may go and so does not hide the ability from the auto-tapper; its
	// filter only decides whether it FIRES.
	SpendRiders []game.ManaSpendRider
}

// ManaAbilityCost names the activation cost of one mana ability.
// Tap is the canonical cost ({T}). Sacrifice is reserved for future
// mana rocks like Lotus Petal — declared on the struct so the wire
// shape is stable, NOT exercised by S15's catalog. Mana / life /
// counter sub-costs land with later sprints when a catalog card
// demands them.
type ManaAbilityCost struct {
	Tap bool
	// Untap is the untap symbol {Q} (CR 107.6; #5458, S82): Pili-Pala's
	// "{2}, {Q}: Add one mana of any color." The source must be tapped.
	// Never beside Tap. See game.ManaAbilityShape.UntapCost.
	Untap bool
	// Sacrifice sacrifices the SOURCE (Treasure, Lotus Petal).
	Sacrifice bool
	// SacrificeOther sacrifices OTHER permanents the activator
	// controls, matched against this spec — Ashnod's Altar's
	// "Sacrifice a creature: Add {C}{C}". Build it with the same
	// constructors an activated ability's cost uses
	// (SacrificeACreature().SacrificeOther, or
	// SacrificeN(n, …).SacrificeOther for "Sacrifice two …", #747),
	// so the two ability kinds share one clause vocabulary and one
	// client picker.
	//
	// Added in the S21 mana-cost pass, which is also what closed
	// the S15 note that sacrifice costs were "reserved for future
	// mana rocks" — they are all live now.
	SacrificeOther *game.TargetSpec

	// TapOthers taps a fixed or X-announced number of untapped permanents the
	// activator controls as part of the cost (#758) — Springleaf
	// Drum's "Tap an untapped creature you control" and Heritage
	// Druid's three Elves. It is the same component an ordinary
	// activated ability carries; build fixed counts with
	// TapAnotherUntapped (or a game.TapOthersCost above one). A
	// variable count is refused here because mana abilities have no X
	// announcement (CR 605.3b).
	//
	// This is not the {T} symbol, so summoning sickness does not stop
	// a creature paying it. The auto-tapper never chooses one of these
	// abilities because selecting which other permanent to tap is a
	// player decision.
	TapOthers *game.TapOthersCost

	// Life is a "Pay N life" component of the activation cost (CR
	// 119.4) — Mana Confluence's "{T}, Pay 1 life: Add one mana of
	// any color". Mirrors game.AbilityCost.Life, which CR 602
	// activated abilities have carried since S21 and the fetchlands
	// already use.
	//
	// This is the S15 note above finally coming true: life was the
	// one "later sprints when a catalog card demands them" sub-cost
	// left, and the S22 mana-rider pass is the batch that demanded
	// it.
	//
	// A COST, not a rider: validated before anything is paid, so an
	// activation at a life total below N is rejected outright and
	// the source does not tap. "Add {R}. This land deals 1 damage to
	// you" is the other thing — see ManaAbility.Rider.
	Life int

	// Energy is "Pay N {E}" (ADR 0129 §5): Aether Hub's "{T}, Pay {E}:
	// Add one mana of any color". Paid after the life; the auto-tapper
	// plans it in the energy tier, before the pain tier.
	Energy int

	// Exert is "Exert this land" / "Exert this creature" (ADR 0130 §4):
	// Arena of Glory's "{R}, {T}, Exert this land: Add {R}{R}". Still a
	// mana ability (CR 605.1a). The auto-tapper never pays it on its
	// own; the player activates the row.
	Exert bool

	// Mana is a mana component of the activation cost — the Signet
	// cycle's "{1}, {T}: Add {W}{U}", Cabal Coffers' "{2}, {T}",
	// the filter lands' "{W/U}, {T}". Scryfall brace grammar.
	//
	// Paid out of the controller's pool before the source taps, and
	// validated with every other component first, so an unaffordable
	// activation fails with the source untouched. An activation sent
	// with auto_tap (#2215, which the client always sends) tops the
	// pool up from the controller's other sources first; the
	// auto-tapper still never plans such a source FOR a spell. See
	// ActivateManaAbility.
	//
	// This is the last of S15's "mana / life / counter sub-costs
	// land with later sprints when a catalog card demands them"
	// note. #267 took life; #352 takes mana, and #789 took the
	// counter case — see RemoveCounters below, which finally empties
	// that sentence.
	Mana string

	// RemoveCounters is a "remove N counters" component (#789):
	// Vivid Creek's "{T}, Remove a charge counter from this land",
	// Ramos's "Remove five +1/+1 counters from Ramos", Mage-Ring
	// Network's "Remove any number of storage counters from this
	// land".
	//
	// Build it with the SAME constructors an activated ability's
	// cost uses, reading the component off the returned AbilityCost:
	//
	//	RemoveCountersFromThis("charge", 1).RemoveCounters
	//	RemoveCountersXFromThis("storage", 0).RemoveCounters
	//
	// One game.CounterRemovalCost with two owners, so the validator,
	// the candidate walk, the enumerator, the view and the client's
	// picker are each written once — the same "one clause
	// vocabulary" reasoning SacrificeOther above was built on.
	//
	// The auto-tapper only plans a source whose counter cost it can
	// decide and pay: the self form, a printed kind, a fixed count,
	// and enough counters right now. A Vivid land with no charge
	// counters left is not a five-colour source and is not planned
	// as one.
	RemoveCounters *game.CounterRemovalCost

	// AddCounter is a cost that puts a counter on the source — Wall
	// of Roots' "Put a -0/-1 counter on this creature: Add {G}"
	// (#1664, the first printed mana ability to use it). The
	// component is declared once and owned by both ability kinds.
	// Build it with AddCounterToThis(kind, n).AddCounter.
	AddCounter *game.CounterAddCost

	// DiscardCards is a "discard N cards" component of the
	// activation cost (#1213) — Skirge Familiar's "Discard a card:
	// Add {B}", the shape `ManaAbilityCost` was missing while
	// `AbilityCost` grew one with #660.
	//
	// Build it with the SAME constructors an activated ability's
	// cost uses, reading the component off the returned AbilityCost:
	//
	//	DiscardACard().DiscardCards
	//	DiscardCardsMatching(1, "a land card", isLand).DiscardCards
	//
	// One game.DiscardCost with two owners, so the validator, the
	// candidate walk, the enumerator, the view and the client's
	// picker are each written once — the same "one clause
	// vocabulary" reasoning SacrificeOther and RemoveCounters above
	// were built on.
	//
	// The auto-tapper never plans a source that has one: which card
	// to pitch is a decision, and the planner makes none.
	DiscardCards *game.DiscardCost

	// ExileCards is an "Exile N cards from your hand" component of the
	// activation cost (#1283) — Cadaverous Bloom's "Exile a card from
	// your hand: Add {B}{B} or {G}{G}". Build it with ExileACardFromHand
	// or ExileCardsFromHand; ExileCardsFromGraveyard is the same
	// component one pile over (#1297), for Molt Tender's "{T}, Exile a
	// card from your graveyard: Add one mana of any color." when it
	// lands. A CR 602 ability declares the component through
	// ExileFromGraveyard / ExileFromHand instead.
	//
	// DiscardCards' sibling and NOT a discard: the cards go to exile
	// through the one exit primitive, fire no discard event and are
	// invisible to madness (game.ExileCost). Nor is it ExileSelf below,
	// which exiles the SOURCE and asks no question.
	//
	// The auto-tapper never plans a source that has one: which card to
	// exile is a decision, and the planner makes none.
	ExileCards *game.ExileCost

	// Reveal is "Reveal any number of <quality> cards from your hand"
	// (#6085) — Rosheen, Roaring Prophet. Build it with RevealAnyNumber.
	// Part of the effect rather than the cost, named with the activation
	// because a mana ability resolves as it is activated (CR 605.3b); see
	// game.ManaAbilityShape.RevealCards. The row's ProducedForPaid reads
	// the cards back as PaidCost.Revealed (Register refuses a row that
	// does not declare one).
	//
	// The auto-tapper never plans a source that has one: which cards to
	// show is the player's decision.
	Reveal *game.RevealCardsCost

	// Forage is "Forage" as part of the activation cost (CR 701.61a,
	// #5397): Thornvault Forager's "{T}, Forage: Add two mana in any
	// combination of colors." The mana-ability spelling of Forage(): the
	// built ability's cost is an either/or over game.ForageAbilityBranches
	// (exile three cards from your graveyard, or sacrifice a Food), the
	// activator names the way as `cost_branch` with the cards in
	// `exile_ids` or the Food in `sacrifice_ids`, and with fewer than
	// three cards and no Food the ability can't be activated (CR 118.3).
	// Paying it records PaidCost.Foraged and emits game.EventForage.
	//
	// Declared beside no SacrificeOther, DiscardCards or ExileCards
	// (Register refuses it): the chosen branch is folded into those
	// clauses. The auto-tapper never plans such an ability — which way
	// to forage is the player's decision.
	Forage bool

	// ExilePermanents is an "Exile a creature you control" component of
	// the activation cost (#1600) — Food Chain's "Exile a creature you
	// control: Add X mana of any one color, where X is 1 plus the
	// exiled creature's mana value." Build it with the same constructor
	// an activated ability's cost uses, reading the component off the
	// returned AbilityCost:
	//
	//	ExileACreatureYouControl().ExilePermanents
	//
	// One game.ExilePermanentsCost with two owners. Not a sacrifice:
	// nothing dies. The exiled permanents ride the paid-cost record to
	// ProducedForPaid (paid.Exiled), and "the exiled creature's mana
	// value" is LastKnownPermanentForEffect(id).ManaValue.
	//
	// The auto-tapper never plans a source that has one: which
	// permanent to exile is a decision, and the planner makes none.
	ExilePermanents *game.ExilePermanentsCost

	// ExileSelf exiles the card that has the ability, out of the zone
	// the ability functions from, as the activation cost (#1228):
	//
	//	Simian Spirit Guide  "Exile this card from your hand: Add {R}."
	//	Elvish Spirit Guide  "Exile this card from your hand: Add {G}."
	//
	// The SAME clause AbilityCost.ExileSelf carries (#1221) — build
	// it with ExileThis().ExileSelf if you are writing one by hand,
	// though ExileFromHandForMana is the constructor that exists for
	// it.
	//
	// Register refuses it on a mana ability that declares no
	// non-battlefield zone (there would be nothing to exile from) and
	// requires it on one that does (there would be no cost at all,
	// and a free repeatable mana source is not a card).
	ExileSelf bool

	// ReturnSelf is "Return this creature to its owner's hand" as a mana
	// ability's cost (Grinning Ignus, S82 older-set gap c005):
	// game.ManaAbilityShape.ReturnSelf. Battlefield only, and never beside
	// Tap, Sacrifice, ExileSelf or Exert (one permanent pays one component,
	// CR 118.3).
	ReturnSelf bool
}

// ZeroUUID is an alias for uuid.Nil. Mostly used in tests to
// distinguish "no target / self" fields from "uninitialised" —
// callers don't need this but having it available keeps the
// effects package self-contained for tests that don't import uuid.
var ZeroUUID = uuid.Nil
