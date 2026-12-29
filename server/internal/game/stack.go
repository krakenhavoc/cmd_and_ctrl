package game

import "github.com/google/uuid"

// stack.go holds the data model for the S13.1 stack: stack items
// (spells / activated abilities / triggered abilities), target
// references, and the cast-time / activation-time parameters that
// flow into them.
//
// The Stack zone (Game.Stack *Zone) keeps the Card slice as the
// source of truth for "which cards are on the stack." StackMeta
// (Game.StackMeta map[uuid.UUID]*StackItem, keyed by Card.InstanceID)
// runs in parallel and carries the announce-time choices: targets,
// modes, X, distribution, hold-priority, split-second.
//
// This dual representation keeps the existing zone plumbing
// (snapshot / clone / WS broadcast / FilterViewFor) untouched, while
// giving the new cast/resolve code a place to attach metadata
// without bloating the Card struct with stack-only fields.

// StackItemKind discriminates between the three things that can sit
// on the stack: cast spells, activated abilities, and triggered
// abilities. Spells reference an actual Card (in Game.Stack);
// abilities reference their *source* card (which stays where it is —
// usually the battlefield). Per CR 608.2n, abilities cease to exist
// on resolution; spells route to graveyard or battlefield.
type StackItemKind string

const (
	// StackItemSpell — a cast spell. Card is the spell itself; resolution
	// routes permanents to battlefield, instants/sorceries to graveyard.
	StackItemSpell StackItemKind = "spell"

	// StackItemActivated — an activated ability. SourceCardID points to
	// the card that produced the ability; the ability ceases to exist
	// on resolution.
	StackItemActivated StackItemKind = "activated"

	// StackItemTriggered — a triggered ability. Same shape as activated
	// for resolution semantics; flagged separately so the UI can label
	// them distinctly and APNAP ordering can apply.
	StackItemTriggered StackItemKind = "triggered"
)

// TargetRefKind discriminates the four shapes of an announce-time
// target reference per the cast/activate UI.
type TargetRefKind string

const (
	// TargetPlayer — a seated player.
	TargetPlayer TargetRefKind = "player"

	// TargetCard — a card by instance ID (battlefield / graveyard /
	// stack — any zone the announce UI surfaced).
	TargetCard TargetRefKind = "card"

	// TargetSelf — the spell or ability targets its own controller.
	// Used for "you draw a card" and similar self-targeting effects.
	TargetSelf TargetRefKind = "self"

	// TargetNone — no target. Used for spells like Wrath of God that
	// have no targeting clause. ID is uuid.Nil.
	TargetNone TargetRefKind = "none"
)

// TargetRef is a single target slot captured at announce time. The
// existence-only re-check on resolution (CR 608.2b) reads ID; if the
// referenced player or card has left the game, the slot is
// considered illegal.
type TargetRef struct {
	Kind TargetRefKind
	ID   uuid.UUID

	// Slot is the index of the target CLAUSE this ref answers,
	// within the clause list that governed the announcement
	// (TargetSpec.Clause(Slot)). Zero — the value every ref carried
	// before #764, in every snapshot and on every wire message — is
	// "the only clause", so nothing needed migrating.
	//
	// Announce order is clause order, so a positional reader
	// (item.Targets[0] is the biter, [1] the victim) is still
	// correct; the slot is what lets the CR 608.2b re-check run each
	// pick against its OWN predicate instead of a union. Added by
	// #764 (ADR 0065 §2).
	Slot int

	// Mode is the index into StackItem.Modes — the mode OCCURRENCE,
	// not the option — whose clause list Slot indexes. Zero for a
	// non-modal item and for the first chosen mode. A repeated mode
	// (CR 700.2d) is two occurrences with the same option index and
	// different Mode values, which is what gives each occurrence its
	// own target group. Added by #764.
	Mode int

	// Splice is the spliced text this ref answers (CR 702.47d, #1989):
	// zero for the spell's own text, k for the k-th entry of
	// StackItem.Spliced (1-based). Slot and Mode then index that text's
	// own clause list. Zero, and so absent on disk and on the wire, for
	// every ref that is not a spliced text's — which is every ref there
	// was before splice.
	Splice int `json:"splice,omitempty"`

	// Epoch is the CR 400.7 object epoch of the permanent this ref
	// named when a PAYLOAD recorded it (StackItem.Payload), so the
	// resolving ability can read that object's last-known information
	// (CR 608.2h) even when its card has since come back as a new one:
	// Orvar's "create a token that's a copy of one of those permanents".
	// Zero everywhere else, and for a payload that records no object:
	// epoch zero is a real epoch, but a ref whose reader wants the
	// object builds it with PayloadObjectRef and reads it back with
	// ObjectRef. Never part of a target announcement. Added by #3859.
	Epoch int `json:"epoch,omitempty"`
}

// PayloadObjectRef is the Payload entry that records one permanent
// OBJECT (a card and its CR 400.7 epoch).
func PayloadObjectRef(o ObjectRef) TargetRef {
	return TargetRef{Kind: TargetCard, ID: o.ID, Epoch: o.Epoch}
}

// Object reads a payload entry back as the object it recorded.
func (r TargetRef) Object() ObjectRef {
	return ObjectRef{ID: r.ID, Epoch: r.Epoch}
}

// StackItem is the metadata for one item on the stack. Lives in
// Game.StackMeta keyed by the underlying Card's InstanceID for
// spells, or by a synthetic ID for abilities (which don't have a
// real card on the stack — the source card stays put).
type StackItem struct {
	// ID is the stack-item identity. For spells this equals the
	// underlying Card.InstanceID (and the card lives in Game.Stack).
	// For abilities this is a freshly-minted uuid.UUID and the source
	// card stays in its origin zone.
	ID uuid.UUID

	// Kind discriminates spell / activated / triggered. Spells route
	// to battlefield or graveyard on resolve; abilities cease to
	// exist (CR 608.2n).
	Kind StackItemKind

	// Controller is the player who controls this item NOW. It starts
	// as the player who cast / activated it (CR 601.2a), who retains
	// priority after announcing (CR 117.3c).
	//
	// For a SPELL it is layer 2's answer (ADR 0104, #1745): a spell's
	// control can be changed by a continuous effect (CR 611.1,
	// CR 613.1b), and stackControlPassLocked materialises the result
	// here, the way materialiseControlLocked materialises a
	// permanent's onto Card.Controller. So every reader of "you" at
	// resolution reads the current controller without being touched.
	// Nothing else writes it after the item is built.
	Controller uuid.UUID

	// BaseController is the player under whose control this item was
	// put on the stack: the caster, or for a copy the player who made
	// it (CR 110.2b, CR 707.10). It is what a spell's control reverts
	// to once every effect that changed it has ended, and it becomes
	// the default controller of the permanent a permanent spell
	// becomes (CR 110.2b).
	//
	// Zero means "Controller is the base", exactly as
	// Card.BaseController does on the battlefield. The first effect
	// that changes the spell's control stamps it
	// (GainControlOfSpellForEffect), so no build site had to learn
	// about it. Added by ADR 0104.
	BaseController uuid.UUID

	// Owner is the player who owns the card (relevant for spells —
	// resolution sends the card to its owner's graveyard, not the
	// controller's). For abilities, equals Controller.
	Owner uuid.UUID

	// SourceCardID points to the card that produced this stack item.
	// For spells, equals ID (the spell IS the card). For abilities,
	// it's the card the ability came from — usually a battlefield
	// permanent that stays in place.
	SourceCardID uuid.UUID

	// SourceEpoch is Card.ObjectEpoch read off the source AS THE ITEM
	// WAS PUT ON THE STACK — the announce-time identity of the OBJECT
	// the ability came from, not of the card (CR 400.7).
	//
	// It exists for the one question SourceCardID cannot answer: is
	// the permanent on the battlefield right now the same permanent
	// whose ability this is? A Loxodon Warhammer bounced and replayed
	// while its equip is on the stack keeps its instance ID and is a
	// NEW OBJECT, and an ability that acts on its own source must
	// refuse the impostor exactly as it refuses a source that simply
	// left. AbilitySourceObjectGoneLocked is that read; equip
	// (AttachSourceForEffect) is its first caller.
	//
	// Stamped by the two announce paths that put an ABILITY of a
	// permanent on the stack — the catalog activation (activated.go)
	// and the manual sandbox one (ActivateAbility) — which are also
	// the only two places a StackItemActivated is built. Meaningless
	// on any other kind, and AbilitySourceGoneForEffect reads the
	// KIND rather than treating some value as a sentinel: zero is a
	// real epoch, since a token created straight onto the
	// battlefield has never changed zones.
	//
	// SourceObject below is the general form (#1418) and is stamped
	// on every ability item. SourceEpoch stays for its readers
	// (ninjutsu, hideaway), which want the POST-cost identity.
	SourceEpoch int

	// SourceObject names the OBJECT this ability came from (#1418,
	// CR 400.7, CR 113.7a): the source's instance ID plus the
	// Card.ObjectEpoch it had when the ability triggered or was
	// activated. For a leaves-the-battlefield trigger of the source
	// itself it is the epoch the permanent had ON THE BATTLEFIELD,
	// the same object ObjectSnapshot.Ref() names, and for an
	// activation it is read before the costs are paid, so a source
	// that was sacrificed to its own ability is still named.
	//
	// It is how a resolving ability tells "this permanent" apart from
	// a new object its card has become: PermanentForEffect(SourceObject)
	// answers with the live permanent only while the epoch still
	// matches, and with the last-known record otherwise.
	// SourceObjectForEffect is the read; effects.Context.SourceRef()
	// and SourcePermanent() are the card-side spellings.
	//
	// Stamped where the item is made rather than in catalog code:
	// the trigger dispatch after Build (stampTriggerSourceLocked),
	// queueHarvestedTriggerLocked for any trigger that reached the
	// queue without one, the two activation announce paths,
	// ScheduleDelayedTriggerForEffect (CR 603.7d: the resolving
	// ability's own source object), the reflexive trigger (CR 603.12:
	// its parent's) and the ability copy (CR 707.10). Zero on a spell,
	// on a trigger with no source card (the monarch), and on an item
	// restored from a snapshot written before the field existed; the
	// ID is the "stamped" bit, since epoch zero is a real epoch.
	SourceObject ObjectRef

	// SourceTurnOvers is the source's Card.TurnOvers when this ability
	// was put on the stack (ADR 0152 §3): CR 701.27f / 701.28e's
	// reference point. An ability that transforms or converts its own
	// source does nothing once the count has moved
	// (SourceTurnedOverSinceForEffect), so two "convert it" triggers
	// from one double-strike hit turn the permanent over once.
	//
	// Stamped beside SourceObject, from the same object, by the same
	// paths; a delayed trigger carries the count from when it was
	// created (DelayedTrigger.SourceTurnOvers). Zero on a spell, and on
	// an item restored from a file written before the field existed,
	// where every card's count is zero too.
	SourceTurnOvers int

	// SourceUntapped records that the source untapped after this
	// ability was put on the stack (#4061, CR 611.2b, CR 701.26b):
	// "for as long as this creature remains tapped" is checked
	// continually from the moment the ability is ACTIVATED, so a source
	// that untaps in response and is tapped again by the time the
	// ability resolves has still broken the duration, and the effect
	// never starts (Preacher's and Vedalken Shackles' rulings).
	//
	// Written only by untapPermanentLocked, which marks every ability
	// item of the permanent that is still on the stack at that moment,
	// and read through SourceUntappedSinceActivationForEffect. A copy
	// of the ability (CR 707.10) is made while the source is as it is
	// and carries the flag. False on a spell, and on a delayed trigger
	// built after the untap. Additive within v9: omitted when false.
	SourceUntapped bool

	// TargetsAreObjects records that Targets holds a delayed triggered
	// ability's objects (DelayedTrigger.Cards: the myriad tokens, "the
	// token" to sacrifice at end of turn) and not targets it chose
	// (#10158). Such an ability "won't affect" an object that has left
	// the zone it was expected in (CR 603.7c), but it still resolves: CR
	// 608.2b's re-check applies only to a spell or ability that specifies
	// targets, so it is never countered for its objects being gone.
	// Stamped by the two delayed-trigger builds for a body registered
	// with no target clause. Additive within v9: omitted when false, and
	// an item restored from an earlier file reads false and keeps the
	// re-check it had.
	TargetsAreObjects bool

	// GrantedBy is the object that GRANTED this ability, for an
	// activated ability of a layer-6 grant (ADR 0093; ADR 0109 §2,
	// owner decision 2): the Aura whose "Enchanted planeswalker has
	// '…'" put the row on SourceCardID — and, since #2709, for a
	// triggered row of a grant too (triggerGrantor: Dire Blunderbuss's
	// "an artifact other than Dire Blunderbuss"). uuid.Nil for an
	// object's own ability and for every spell.
	//
	// The source is still the permanent that HAS the ability — it pays
	// the loyalty, and "you" is its controller — but some of the text a
	// granted ability carries is the grantor's. CR 114.2: "[Player] gets
	// an emblem with [ability]" is an emblem with the granted text, which
	// is Teferi's Talent's printing and not the planeswalker's, so the
	// emblem is filed under the grantor's catalog key
	// (effects.CreateEmblem reads this field through Context.Grantor).
	//
	// Stamped at the announce from the row's AbilityOrigin, because the
	// grant may be gone by resolution (the Aura destroyed in response),
	// and carried by a CR 707.10 copy, which copies the text.
	GrantedBy uuid.UUID

	// Label is a free-text caller-provided string for ability items
	// ("Goblin Bombardment damage", "Counterspell ETB"). Empty for
	// spells (the card name is sufficient labeling).
	Label string

	// DoubledBy identifies the CR 603.2d effect that added this trigger
	// instance. It is empty on the original and on non-trigger items.
	DoubledBy     uuid.UUID
	DoubledByName string

	// Targets are the announce-time target slots. Empty slice means
	// "no targets" (TargetNone or no targeting clause). Re-checked at
	// resolution per CR 608.2b — see resolveTopOfStackLocked in
	// mutations.go.
	Targets []TargetRef

	// Spliced is the rules text other cards added to this spell by
	// splice (CR 702.47a, #1989, ADR 0202), in the order their effects
	// happen (CR 702.47b), each with the targets chosen for it
	// (CR 702.47d). Targets above stays the spell's own text's, so every
	// reader of item.Targets reads what it always did; AllTargets is the
	// spell's whole target list. Nil for every spell nothing was spliced
	// onto and for every ability. A CR 707.10 copy carries it.
	Spliced []SplicedText

	// Payload is what the effect that CREATED this item had to tell
	// it — the cards that were revealed, the creature that was
	// sacrificed, the player that was chosen. A reflexive trigger
	// (CR 603.12, reflexive.go) and an event-conditioned delayed
	// trigger (delayed.go) carry one; so does a harvested trigger whose
	// fill-in Build records what it saw as the ability triggered
	// (Valakut Exploration's "cards exiled with this enchantment",
	// ADR 0041 P9). It is empty on every cast spell.
	//
	// Separate from Targets because the two mean different things
	// and one of them is rewritten: Targets is the announce-time
	// TARGET choice, replaced wholesale when a pick_target prompt is
	// answered, so a payload parked there would be lost on exactly
	// the triggers that most need one. Nothing re-checks Payload
	// against the board — a payload is a record of what happened,
	// not a target, so hexproof and CR 608.2b are both irrelevant to
	// it and the Effect checks what it still needs itself.
	//
	// Added in #636.
	Payload []TargetRef

	// Trigger is what the TRIGGERING EVENT was, for an item the
	// harvester put here — the damage amount, the object that left
	// with its CR 603.10 last-known characteristics, the counters
	// placed, the spell cast, the ability activated. Nil on every
	// cast spell, every activated ability and every reflexive
	// trigger, which have no triggering event to carry.
	//
	// Stamped once, where the item is built, and read in two places
	// that are a priority round apart: the ability's TARGET CLAUSE as
	// it is put on the stack (CR 603.3d — Scrap Trawler's "with
	// lesser mana value" is lesser than a mana value only this field
	// remembers), and its EFFECT at resolution, through
	// effects.Context.Trigger().
	//
	// DATA rather than a value captured in the Effect closure, which
	// is where every card that needed one used to put it. A closure
	// reaches resolution and reaches nothing else: not the clause
	// that runs before it, not the snapshot (a func has no wire
	// form), and not — the reason this field exists at all — a CR
	// 707.10 COPY of the ability, which "copies any choices made when
	// it triggered" and must resolve against the same event the
	// original does. See trigger_event.go.
	//
	// Added in #1223.
	Trigger *TriggerContext

	// Modes is the list of mode indices chosen at announce time for
	// modal spells / abilities. Empty for non-modal items.
	Modes []int

	// XValue is the announce-time value of X for variable-cost spells.
	// Sandbox: the engine doesn't recompute mana cost — the player
	// already paid manually. Surfaced on the wire so opponents see X.
	XValue int

	// Distribution maps target ID → portion for "N damage divided as
	// you choose among …" (CR 601.2d). Written at announce by
	// settleDistribution — every target of a divided clause assigned
	// at least 1, the shares summing to the clause's amount — for a
	// cast, an activation and a trigger's pick_target walk alike, and
	// read at resolution by the card (effects.DealDividedDamage): a
	// target that became illegal takes nothing and its share is not
	// redistributed (CR 608.2b). Carried by clone, snapshot and copy
	// (CR 707.10), remapped by a retarget (CR 115.7c). #1563.
	Distribution map[uuid.UUID]int

	// KeywordDivision is an announced "distribute the sacrificed
	// creature's keyword abilities among … target creatures" (Some
	// Disassembly Required, S82 GAP12, keyword_division.go): each keyword
	// ability and the target it goes to. Written at activation, carried
	// by clone, snapshot and copy, remapped by a retarget. Nil for every
	// other item.
	KeywordDivision []DividedKeyword

	// TargetChoosers names, for each clause of the announcement that
	// an opponent chose ("target creature of an opponent's choice",
	// TargetSpec.ChosenByOpponent), the opponent who chose it (#2055).
	// The choice of opponent is part of the announcement and cannot be
	// changed (the Magus of the Arena ruling): it is bound onto the
	// item's clause copies for the CR 608.2b re-check and for a CR
	// 115.7 retarget, which both read "they control" against it.
	// Carried by clone, snapshot and copy (CR 707.10). Nil on every
	// item without such a clause.
	TargetChoosers []TargetChooser

	// TargetObjects is the object each card target was as it was chosen,
	// so a card that left and came back is not taken for it
	// (target_object.go). Written as the targets are announced or
	// changed, carried by clone and snapshot, and dropped as the item
	// begins to resolve. Nil for an item with no card target.
	TargetObjects []ObjectRef

	// IllegalTargets are the targets that were illegal as this item began
	// to resolve; for a spell, only the ones that had become new objects
	// (settleSpellTargetsLocked). A step that runs after a prompt or a replaced
	// move gets the item back as an AskedItem, which has no target
	// clauses to judge them by again. Nil when every target was legal.
	IllegalTargets []TargetRef

	// ModeChooser is the opponent who chose this spell's mode, for a
	// spell whose ModeSpec is ChosenByOpponent ("An opponent chooses one
	// —", CR 700.2e, #5771): the "that player" of its bullets (Fatal
	// Lore's "target creatures that player controls", Misfortune's
	// "deals 4 damage to that player"). Fixed as the spell is cast, read
	// by the CR 608.2b re-check (TargetSource.modeChooser) and by the
	// card (effects.Context.ModeChooser). Carried by clone, snapshot and
	// copy (CR 707.10). uuid.Nil on every other item.
	ModeChooser uuid.UUID

	// Paid is what this announcement actually cost: the counters
	// removed or added, the life paid, and — since #761 — the mana
	// tokens that left the pool, or the fact that the engine waived
	// the charge (PaidCost.OnPaper).
	//
	// DATA, not a closure, and stamped at announce for the same
	// reason XValue is: by the time the item resolves the counters
	// are gone, the mana has been spent and the Treasure that made
	// it may have been sacrificed, so nothing downstream could
	// recompute any of it. Converge, sunburst, adamant, "if no mana
	// was spent" and "for each counter removed this way" are all one
	// read of this field.
	//
	// A COPY of a spell carries an empty record (CR 707.10, the
	// Dawnglow Infusion ruling): mana is not an object, so nothing
	// was spent to cast the copy. That is a real zero rather than an
	// unknown — NoManaSpent is true of a copy, and it should be.
	//
	// Added in #789 (the counter half) and #761 (the mana half).
	Paid PaidCost

	// HoldPriority signals that the controller did NOT want priority
	// to rotate to the next seat after the announce. Used for
	// chaining casts (e.g. cast Lightning Bolt holding priority, then
	// cast another spell on top). PassPriority honours this flag and
	// keeps PriorityHolder unchanged for one cycle.
	HoldPriority bool

	// CastFromZone is the zone a spell was cast from — "hand", or
	// "command" for a commander, or "exile" under an impulse grant
	// (S21 sub-PR 6). Empty for ability items, which aren't cast from
	// anywhere.
	//
	// Stamped at announce because it stops being readable a moment
	// later: CR 601.2a moves the card to the stack, and nothing on
	// the card remembers where it came from. Wash Away's "target
	// spell that wasn't cast from its owner's hand" is the first
	// consumer; the source-zone question is a common one in
	// Commander (Appa's "whenever you cast a spell from exile" wants
	// the same fact on EventCast). Added in S22.
	CastFromZone ZoneKind

	// CastOrdinal is which spell this was among the spells its caster cast
	// this turn (1 for the first), stamped as the spell became cast
	// (CR 601.2i) from the per-turn tally, so a spell cast in response does
	// not move it. Zero for an item that is not a cast spell. Carried onto
	// the permanent's CastProvenance (CR 400.7d): Codespell Cleric's "if it
	// was the second spell you cast this turn". Additive within the
	// snapshot version.
	CastOrdinal int

	// AltCost is the Key of the alternative cost paid to cast this
	// spell — "overload", "evoke", "cleave" — or empty when the
	// caster paid the printed mana cost (CR 118.9). Read back at
	// resolution through effects.Context.PaidAltCost, so a card whose
	// text changes with the cost branches on it: an overloaded
	// Cyclonic Rift bounces everything, a hard-cast one bounces one
	// thing, and they are the same StackItem shape apart from this
	// field. Also drives evoke's sacrifice-on-entry trigger and the
	// CR 608.2b re-check's choice of target clause. Added in S22.
	AltCost string

	// AltCostLabel is the claimed offer's clause as the caster was shown it
	// ("Overload {6}{U}", "Dash {3}{R}", "If you control a commander, cast
	// it without paying its mana cost"), stamped at announce from the offer
	// AltCost names (tap99). Display only: nothing reads it back, and an
	// item restored from a snapshot written before it existed shows the
	// key, as it always did. Carried onto a copy with AltCost (CR 707.10).
	// Additive within the snapshot version.
	AltCostLabel string

	// MutateUnder is a mutating creature spell's answer to CR
	// 702.140c's question: true puts it under the creature it merges
	// with, false (the default, and the answer of a chooser who left)
	// on top. Written by the over/under prompt while the resolution's
	// tail is held (mutate.go, ADR 0223).
	MutateUnder bool

	// Foretold marks a spell cast from a FORETOLD CARD — CR 702.143c's
	// "if this spell was foretold", which Poison the Cup, Haunting
	// Voyage and Starnheim Unleashed read.
	//
	// Distinct from `AltCost == "foretell"`, and the difference is the
	// rule: a spell is foretold because the CARD was foretold, not
	// because the foretell cost was the one paid. An effect that let
	// its owner cast a foretold card some other way would still be
	// casting a foretold card.
	//
	// Stamped at announce from the card in its source zone, because
	// that is the last moment the fact is readable: CR 406.3a turns
	// the card face up as it is cast, and ADR 0069 decision 5 makes
	// that MoveCard's unconditional ClearFaceDown. Added for #658.
	Foretold bool

	// ForetoldOnTurnsBegun is the foretold card's stamp
	// (Card.ForetoldOnTurnsBegun), copied at announce with Foretold
	// (S9-15, #6479): its owner's turn count as it was foretold. Zero
	// for a spell that was not foretold.
	ForetoldOnTurnsBegun int

	// OwnFlashCast marks a spell cast with its own "you may cast this
	// spell as though it had flash" at a time a sorcery couldn't have
	// been cast, when no other permission would have let it be cast then
	// (Necromancy, #3156; flash_cleanup_sacrifice.go). Stamped at
	// announce, the only moment the timing is known; the permanent the
	// spell becomes is sacrificed at the beginning of the next cleanup
	// step. Never set on a copy: a copy is not cast.
	OwnFlashCast bool

	// CastValues are the numbers the spell fixed AS IT WAS CAST, keyed by
	// the name its catalog entry gave them (CR 601.2i; #3781,
	// cast_time_values.go): Lifestream's Blessing's "X is the greatest
	// power among creatures you controlled as you cast this spell". Read
	// at resolution through effects.Context.CastValue. Nil for a spell
	// that records nothing. A copy keeps its original's (CR 707.10).
	CastValues map[string]int

	// EntersTapped marks a spell cast through a permission that says
	// "if you cast a spell this way, that <permanent> enters tapped"
	// (CastPermission.EntersTapped; Edgar, Master Machinist, #3768).
	// Stamped at announce, where the permission is consumed, and seeded
	// onto the entry event as the spell resolves into a permanent, so it
	// enters tapped through the CR 614 pipeline. Never set on a copy: a
	// copy was not cast this way (CR 707.10).
	EntersTapped bool

	// EntryRolls is the kept results of "As this permanent enters, roll
	// X d6" (Neverwinter Hydra, #5682; EntryCountersFromCast.RollXSides),
	// rolled as the spell resolves and before its entry begins, in the
	// order rolled. Nil for every other spell, and for one whose X was 0.
	EntryRolls []int

	// FaceDown is the CR 708.2 state a spell CAST FACE DOWN
	// (CR 708.4) resolves into — FaceDownMorphed for a morph or a
	// megamorph, FaceDownDisguised for a disguise, and the zero value
	// for every other spell in the game.
	//
	// It rides the item because the permanent is a different object
	// from the spell (CR 400.7) and MoveCard clears the face-down
	// state on every zone change (ADR 0069 decision 5) — so "it was
	// cast face down, therefore it enters face down" has to be
	// carried across the move rather than read off the card on the
	// far side of it. Stack resolution seeds it onto the entry event
	// and the ONE entry finisher applies it, which is how the CR 614
	// window, the pause-and-resume and the undo path come free.
	//
	// Distinct from `AltCost == "morph"` for the reason Foretold is
	// distinct from `AltCost == "foretell"`: the fact is about the
	// OBJECT, and an effect that cast a card face down some other way
	// would still produce a face-down permanent. Added for #1194
	// (ADR 0082 decision 3).
	FaceDown FaceDownKind

	// AltCostExiles is CR 702.34a's flashback clause as a FACT about
	// this stack object: "exile this card instead of putting it
	// anywhere else any time it would leave the stack".
	//
	// It rides the item rather than being re-derived from the catalog
	// because since ADR 0066 an alternative cost can be GRANTED — a
	// card Snapcaster gave flashback to was cast for a cost the
	// catalog has never heard of, and the permission that granted it
	// is usually gone by the time the spell leaves the stack. CR
	// 400.7g is the rule: the granted ability is part of the object on
	// the stack.
	//
	// False on a spell cast for its printed cost, and on a game
	// restored from a snapshot written before this field — for which
	// altCostExilesFromStack still falls back to the catalog, so a
	// printed flashback behaves exactly as it did.
	AltCostExiles bool

	// IsCopy marks a spell item that is a COPY of another spell
	// (CR 707.10) rather than a cast card — Reverberate's output,
	// Twincast's, the second half of a storm count. Set only on
	// StackItemSpell items created by CopySpellForEffect.
	//
	// One rule hangs off it and it is the one that matters: a copy
	// is not a card, so when it finishes resolving (or is countered
	// by game rules for illegal targets) it CEASES TO EXIST rather
	// than going to a graveyard. Route a copy to the graveyard
	// instead and a phantom Lightning Bolt accumulates in somebody's
	// yard, where it is countable by Tarmogoyf, castable by
	// flashback, and returnable by Regrowth. See
	// ceaseToExistLocked in spell_copy.go. The same holds for every
	// OTHER way off the stack — countered, bounced, exiled — and
	// routeCardToZoneLocked reads this flag to end the copy there
	// (#1340, CR 707.10a; spellCopyLeavesStackLocked).
	//
	// It is NOT "this spell wasn't cast" either: a copy of a card (CR
	// 707.12) and a prepared spell (CR 722.3c) are copies their
	// controller casts. Ask WasCast for that.
	//
	// It is NOT a "don't fire triggers" flag. A resolving copy deals
	// its damage, draws its cards and fires everything a cast spell
	// would; what a copy never does is trigger "whenever you CAST",
	// and that falls out of CopySpellForEffect emitting no
	// EventCast rather than out of a check on this field.
	//
	// Added in S30 (#95).
	IsCopy bool

	// ExileWithCounter, when set, is the kind of counter this spell's
	// card is exiled WITH instead of going to its owner's graveyard as
	// it resolves (Goliath Daydreamer: "exile that card with a dream
	// counter on it instead of putting it into your graveyard as it
	// resolves"). Resolution only, like buyback and the Adventure
	// exile: a countered or fizzled spell goes to the graveyard. Set by
	// MarkSpellExilesWithCounterForEffect; never on a copy.
	ExileWithCounter string `json:"exileWithCounter,omitempty"`

	// ExileAndPlot is Lilah, Undefeated Slickshot's "exile that spell
	// instead of putting it into your graveyard as it resolves. If you do,
	// it becomes plotted" as a fact about this stack object. Resolution
	// only, like ExileWithCounter: a countered or fizzled spell goes to the
	// graveyard. Set by MarkSpellExilesAndPlotsForEffect; never on a copy.
	ExileAndPlot bool `json:"exileAndPlot,omitempty"`

	// ExileAndReturn is Feather, the Redeemed's "exile that card instead of
	// putting it into your graveyard as it resolves. If you do, return it to
	// your hand at the beginning of the next end step" as a fact about this
	// stack object. Resolution only, like ExileAndPlot: a countered or
	// fizzled spell goes to the graveyard. Set by
	// MarkSpellExilesAndReturnsForEffect; never on a copy.
	ExileAndReturn bool `json:"exileAndReturn,omitempty"`

	// HandInsteadOfGraveyard is Soulfire Grand Master's "put that card into your
	// hand instead of into your graveyard as it resolves" as a fact about this
	// stack object (a spent NextSpellPromise.HandInsteadOfGraveyard). Resolution
	// only, like ExileAndReturn: a countered or fizzled spell goes to the
	// graveyard. It is one of the resolution exits; never set on a copy.
	// Additive within the snapshot version.
	HandInsteadOfGraveyard bool `json:"handInsteadOfGraveyard,omitempty"`

	// ExileAndSuspend, when positive, is Gandalf of the Secret Fire's
	// "exile that card with three time counters on it instead of putting
	// it into your graveyard as it resolves. Then if the exiled card
	// doesn't have suspend, it gains suspend" as a fact about this stack
	// object: the number of time counters. Resolution only, like
	// ExileWithCounter: a countered or fizzled spell goes to the
	// graveyard. Set by MarkSpellExilesAndSuspendsForEffect; never on a
	// copy.
	ExileAndSuspend int `json:"exileAndSuspend,omitempty"`

	// ExileInsteadOfGraveyard is "If that spell would be put into your
	// graveyard, exile it instead" as a fact about this stack object
	// (Torrential Gearhulk, Emet-Selch of the Third Seat; #3863). The
	// narrower sibling of AltCostExiles: it replaces only a move to the
	// owner's graveyard, on every path that would make one — resolving
	// (where it is one of the CR 616.1 resolution exits beside buyback
	// and rebound), being countered, or fizzling. A spell returned to
	// a hand or put into a library goes there. Stamped at the cast from
	// the permission that granted it, because that permission is usually
	// gone by the time the spell leaves the stack (CR 400.7g). Never set
	// on a copy.
	ExileInsteadOfGraveyard bool `json:"exileInsteadOfGraveyard,omitempty"`

	// ExileLinkedTo is "you may exile that spell instead of putting it into
	// its owner's graveyard as it resolves" with CR 607.2a's link: the
	// spell, when it resolves, is exiled "with" this object (Forger's
	// Foundry), which later reads the cards exiled with it. Resolution
	// only: a countered or fizzled spell goes to the graveyard. Set by
	// MarkSpellExilesLinkedForEffect; never on a copy. Added in the S79 SOC
	// run (additive within the snapshot version).
	ExileLinkedTo *PermissionCardRef `json:"exileLinkedTo,omitempty"`

	// BottomInsteadOfGraveyard is "If that spell would be put into a
	// graveyard, put it on the bottom of its owner's library instead"
	// (Quintorius, Loremaster) as a fact about this stack object: the
	// sibling of ExileInsteadOfGraveyard with the library's bottom as the
	// destination. It replaces only a move to the owner's graveyard, on
	// every path that would make one (resolving, being countered, or
	// fizzling); a spell returned to a hand or put into a library goes
	// there. Stamped at the cast from the permission that granted it
	// (CR 400.7g). Never set on a copy. Added in the S79 SOC run.
	BottomInsteadOfGraveyard bool `json:"bottomInsteadOfGraveyard,omitempty"`

	// Uncopyable is "This ability can't be copied" as a fact about
	// this stack object (#1574, ADR 0043 Decision 20). Set at
	// activation from ActivatedAbilityShape.Uncopyable; a triggered
	// ability that printed the clause would set it in its Build, since
	// the item is the declaration there. CopyAbilityForEffect refuses
	// an item that carries it, and nothing else reads it: the item
	// stays a legal target for "copy target ability" (the copy is
	// simply not made) and for "counter target ability".
	//
	// On the item rather than re-derived from the catalog at copy
	// time for AltCostExiles' reason (CR 400.7g): the ability belongs
	// to the object that activated it, and that object may have left,
	// changed face or lost the grant by the time something tries to
	// copy it.
	Uncopyable bool

	// Cycling marks an activated ability item as a CYCLING ability
	// (CR 702.29a, ActivatedAbilityShape.Cycling), stamped at activation.
	// A draw made while it resolves knows it was caused by a cycling ability
	// and which card was cycled (ReplacementEvent.DrawCycled, #6169):
	// Unpredictable Cyclone's "If a cycling ability of another nonland card
	// would cause you to draw a card". On the item for Uncopyable's reason:
	// the cycled card is in the graveyard by then (CR 702.29c).
	Cycling bool

	// CantBeCountered is the marks that say this one SPELL can't be
	// countered (ADR 0106 §4 decision 4, #1806): "Target spell can't
	// be countered" (Vexing Shusher) resolving against it, and a
	// one-use "the next spell you cast this turn can't be countered"
	// promise (Insist) that it spent as it became cast (CR 601.2i).
	// One entry per source, so two promises spent on one spell are two
	// marks. Read only by spellCantBeCounteredLocked, the gate every
	// counter verb and the stack chip ask (cant_be_countered.go).
	//
	// It lives on the OBJECT, so it lasts exactly as long as this item
	// is on the stack and no longer (CR 400.7): resolving, being
	// countered by a verb that ignores the gate, or moving ends it with
	// the item. A stolen spell keeps it (ADR 0104), because a mark is
	// about the spell, not a player. A COPY never has it: an effect is
	// not a copiable value (CR 707.2), and createSpellCopyLocked builds
	// the copy's item from scratch, naming only what CR 707.10 copies.
	//
	// Plain data, and never mutated in place: a writer replaces the
	// slice (markSpellCantBeCounteredLocked), so an undo snapshot that
	// cloned the item before the mark keeps the item as it was.
	CantBeCountered []CounterShieldMark

	// PromisedCounters is the "enters with an additional counter" marks
	// a spent next-spell promise (Savage Summoning) wrote onto this
	// SPELL as it became cast (#1852, CR 601.2i), or that a resolving
	// effect wrote onto it while it waited on the stack
	// (MarkSpellEntersWithCountersForEffect, Wildgrowth Archaic's cast
	// trigger), or that the cast permission it was cast through
	// carried (CastPermission.EntersWithCounters, Mikey & Don, #4679).
	// All write through addPromisedCounterLocked. Read by
	// applyCastEntryCountersLocked, so the counters ride the entry
	// pipeline. Object-scoped like CantBeCountered: a copy never has
	// them, and they end with the item. Never mutated in place.
	PromisedCounters []PromisedCounter

	// HadConvoke says this SPELL had convoke as it became cast (#5647,
	// CR 601.2i): printed on it (CardDef.TapCost), given by a permanent
	// ("Noncreature spells you cast have convoke", Caetus, Sea Tyrant of
	// Segovia) or by a next-spell promise (Wand of the Worldsoul).
	// Stamped by the cast just before the promise is spent, because the
	// promise is gone by the time EventCast is out and "whenever you
	// cast a spell that has convoke" (Joyful Stormsculptor) asks then.
	// Whether any creature was tapped is a different fact
	// (Paid.Convoked). Read through SpellHadConvokeForEffect. A copy is
	// not cast (CR 707.10), so createSpellCopyLocked leaves it false.
	HadConvoke bool

	// SplitSecond marks an item as having split second (CR 702.61).
	// While any stack item has SplitSecond set, no further casts /
	// activations are legal except mana abilities and special
	// actions. Game.SplitSecondActive mirrors this for fast lookup.
	SplitSecond bool

	// Seq is the StackMeta insertion order, stamped via
	// nextStackSeqLocked when the item lands in the map. Ability
	// resolution picks the highest Seq so abilities resolve LIFO
	// (CR 608.1) instead of in map-iteration order. Items from
	// snapshots predating the field carry 0 and tie-break
	// arbitrarily among themselves.
	Seq uint64

	// Effect is the resolution callback for ability items (activated
	// / triggered). resolveTopAbilityLocked runs it after the CR
	// 608.2b target re-check passes and the EventResolve breadcrumb
	// is emitted; the item has already been removed from StackMeta
	// by then. Nil means the ability has no engine-side effect on
	// resolution — the S13.1 manual-sandbox shape, where players
	// resolve the ability by hand (AnnounceTrigger, ActivateAbility
	// for non-catalog cards).
	//
	// Runs under g.mu held in write mode: the callback MUST NOT call
	// public locking mutators — stay on the *ForEffect surface in
	// effect_api.go. It receives the live game rather than capturing
	// one so an item copied into an undo snapshot (cloneStackItem)
	// resolves against whichever Game it's restored into. For the
	// same reason it must not capture pointers into zone slices —
	// read the source / controller / targets off `item` instead.
	//
	// Not serialised: StackItem never crosses the wire (the protocol
	// package projects its own StackItemView) and games aren't
	// persisted, so a func field is safe here. Added in S19 — the
	// "triggers actually use the stack" completeness fix.
	Effect func(g *Game, item *StackItem) error

	// Body and Params are the DATA twin of Effect for an item whose
	// behaviour is a registered body (ADR 0041 phase 3, tier 2, #1497):
	// a fired delayed trigger. When Body is set, Effect is derived from
	// it, and a snapshot carries Body/Params instead of counting Effect
	// as a closure it cannot keep — restore re-derives Effect through
	// the running binary. Empty for every other item.
	Body   string
	Params EffectParams

	// Ordered marks a pending trigger whose controller has already
	// answered a CR 603.3b ordering prompt covering it. The APNAP
	// drain re-prompts a seat only when it holds ≥2 differing
	// triggers of which at least one is not yet Ordered — so a
	// resolved prompt drains without asking again, while a trigger
	// that arrives afterwards re-opens the question with the full
	// list. Meaningless once the item is on the stack. Added in S19
	// sub-PR 8.
	Ordered bool

	// Commutes marks a pending trigger whose resolution commutes with
	// every other Commutes item: whatever order a batch of them
	// resolves in, the board afterwards is the same. seatNeedsTriggerOrder
	// skips the CR 603.3b ordering prompt for a seat whose whole batch
	// is Commutes items (#1511), because a question whose every answer
	// gives the same game is a click, not a choice.
	//
	// The class is CLOSED and engine-owned. The only writer is the
	// prowess trigger's Build (prowess.go), and ADR 0018's #1511
	// amendment carries the argument for why prowess instances commute
	// with each other. Commutativity is a property of an effect PAIR,
	// not of one effect, so a new member has to be argued against every
	// existing member there first — never set it from a card file.
	// It says nothing about how an item orders against a trigger
	// OUTSIDE the class: a batch with even one of those still prompts.
	//
	// Carried by Clone and the snapshot like Ordered. Meaningless once
	// the item is on the stack.
	Commutes bool

	// TargetsAnnouncePending marks a queued triggered ability whose
	// targets are chosen but whose CR 115.3 "becomes the target" event
	// has not been emitted yet (#1539). CR 603.3d chooses a trigger's
	// targets as it is put on the stack, and a trigger that fires
	// during that placement waits until the whole CR 603.3b batch is
	// on the stack. So the event belongs to the drain that PLACES the
	// item (drainPendingTriggersAPNAPLocked), which emits it and clears
	// this flag, and never to the moment the target prompt closed: the
	// batch may still be held behind an ordering prompt or a batch-
	// mate's announcement, and a trigger harvested then would join the
	// batch that targeted.
	//
	// Carried by Clone and the snapshot like Ordered, because a batch
	// held behind its ordering prompt is a restore point. Always false
	// once the item is on the stack.
	TargetsAnnouncePending bool

	// Optional is the CR 603.5 "you may" of an optional triggered
	// ability, or of an activated ability whose whole effect is one
	// (ADR 0197 §10, #2731): who is asked and how, asked as the item
	// resolves (#2494, optional_trigger.go). Nil for every other item.
	// Plain data, carried by Clone and the snapshot.
	Optional *OptionalTrigger

	// modeSpec is the ModeSpec an ability item was announced under,
	// so the CR 608.2b re-check can find the clause list of the mode
	// OCCURRENCE a TargetRef names. Nil for a spell (looked up by
	// oracle ID, like its targetSpec) and for every non-modal
	// ability. Unexported: set by the harvester and the activation
	// path, shared by cloneStackItem, re-derived on restore. Added
	// by #764.
	modeSpec *ModeSpec

	// targetSpec is the S20 TargetSpec a targeted ability item was
	// built against, so resolveTopAbilityLocked can run the same
	// predicate re-check spells get (CR 608.2b). Nil for spells
	// (their spec is looked up by oracle ID) and for free-form
	// abilities (existence check only). Unexported: set by the
	// harvester, copied by cloneStackItem. Added in S20 sub-PR 2.
	targetSpec *TargetSpec
}

// WasCast reports whether this item is a spell that was cast. A copy put
// onto the stack was not (CR 707.10), even when what it copies is itself a
// copy that was cast; a copy of a card (CR 707.12) and a prepared spell (CR
// 722.3c) were, and are IsCopy all the same. castSpellLocked stamps the zone
// every spell was cast from, and a stack copy never has one.
func (s *StackItem) WasCast() bool {
	return s != nil && s.Kind == StackItemSpell && (!s.IsCopy || s.CastFromZone != "")
}
