package game

import (
	"math"
	"sort"

	"github.com/google/uuid"
)

// layers.go is the S16 continuous-effect engine skeleton (CR 613).
//
// Sub-PR 1 ships the types + the public recompute entry point as a
// no-op pass — there are no static abilities in the catalog yet, so
// every "recompute" just advances LastResolvedVersion to the current
// LayerVersion. The engine has shape; nothing is observable until
// sub-PR 3 (`Spec.Static` + Glorious Anthem) gives the recompute
// actual work.
//
// Layer ordering follows CR 613:
//   1. Copy effects (Clone) — landed in S16.5 as a rewrite of the
//      copiable-value baseline (Card.PrintedSelf), not as an effect
//      in this bucket; ADR 0043. Copies with a duration (Mirage
//      Mirror, Cytoshape) are materialised onto the same baseline
//      before the pass, in timestamp order (#1593, duration_copy.go),
//      so the Layer1Copy bucket stays empty.
//   2. Control-changing effects (Mind Control) — S24. The output
//      lands in Characteristic.Controller and is materialised back
//      onto Card.Controller at the end of the pass; see
//      materialiseControlLocked for why that, and not an
//      EffectiveController() accessor plus a 385-site sweep.
//   3. Text-changing effects — out of scope for the layer foundation.
//   4. Type-changing effects (Mycosynth Lattice) — sub-PR 4.
//   5. Color-changing effects — engine stub in S16; first used by
//      Kenrith's Transformation and Song of the Dryads (ADR 0046).
//   6. Ability-changing effects (Lord of Atlantis grants) — sub-PR 4.
//   7. Power / toughness — sub-layers 7a (CDA, Tarmogoyf), 7b (set),
//      7c (modify, Glorious Anthem), 7d (counters, delegates to
//      CurrentPower/CurrentToughness), 7e (switch).
//
// Dependency ordering (CR 613.8) lives in layer_dependency.go: a
// bucket with two or more effects is ordered by dependency rather
// than by timestamp alone, decided by trial application rather than
// by a declaration on every card (ADR 0067). ADR 0012 and ADR 0043 §5
// deferred it on the grounds that no catalog pair could produce a
// dependency; that stopped being true on 2026-09-13, when Urborg,
// Tomb of Yawgmoth met Song of the Dryads and Arixmethes, and
// Maskwood Nexus met crew, The Warring Triad and Arixmethes.
//
// Ability removal (CR 613.1f) is applied in the layer it happens in
// and reaches forwards only: a source silenced in layer 6 still
// applied in layers 1-5, and an effect that already started applying
// carries on into the later layers (CR 613.6). That is why one pass
// is enough — see recomputeLayersLocked.

// Layer is one of CR 613's seven continuous-effect application
// stages. Layer7PT carries a SubLayer; the others ignore it.
type Layer int

const (
	Layer1Copy    Layer = 1
	Layer2Control Layer = 2
	Layer3Text    Layer = 3
	Layer4Type    Layer = 4
	Layer5Color   Layer = 5
	Layer6Ability Layer = 6
	Layer7PT      Layer = 7
)

// SubLayer scopes Layer7PT into CR 613.4's a–e fan-out:
//
//	7a — characteristic-defining abilities setting P/T (Tarmogoyf)
//	7b — effects setting P/T to specific values
//	7c — effects modifying P/T (Glorious Anthem +1/+1)
//	7d — counter modifications (+1/+1, -1/-1)
//	7e — switch effects (P/T swap)
//
// The names follow the older Comprehensive Rules. The pinned edition
// (AGENTS.md §6) applies counters in 7c with the modifying effects (CR
// 613.4c) and calls the switch layer 7d (CR 613.4d). The order is the
// same: the engine adds the P/T counters after the pass
// (ptWithCounters), and a switch crosses them (Characteristic.PTSwitched,
// #3996). SubLayer7D_Counters has no effects in it.
//
// Sub-layer is ignored for layers 1-6.
type SubLayer int

const (
	SubLayer7A_CDA SubLayer = iota
	SubLayer7B_Set
	SubLayer7C_Modify
	SubLayer7D_Counters
	SubLayer7E_Switch
)

// ContinuousEffect is one continuous effect contributed by a static
// ability on a battlefield permanent. Sub-PR 3 introduces the first
// concrete implementation when `Spec.Static` lands; sub-PR 1 ships
// the interface so dependent code (layers.go, view.go, the engine
// loop) can compile against a stable shape.
//
// Layer + Timestamp drive the application order: lower layer first,
// ties broken by earlier timestamp. AppliesTo is evaluated per
// candidate permanent; Apply mutates the candidate's Characteristic
// in place. Apply receives the source card so "creatures you
// control" predicates can read source.Controller.
type ContinuousEffect interface {
	Layer() (Layer, SubLayer)
	Timestamp() int64
	AppliesTo(target *Card, g *Game) bool
	Apply(c *Characteristic, target *Card, g *Game)

	// RemovesAbilities reports whether this is a CR 613.1f
	// ability-removing effect. True means the engine empties the
	// target's ability list and stamps
	// Characteristic.AbilitiesRemoved BEFORE calling Apply, so an
	// effect that removes and grants in one breath ("has
	// indestructible, and it loses all OTHER abilities") only has to
	// append the part it keeps.
	//
	// It is a declaration rather than something Apply does for
	// itself because the removal is load-bearing outside its own
	// Apply: the pass has to know which permanents were silenced and
	// IN WHICH LAYER, so it can stop their effects from starting in
	// the layers that come after (CR 613.6), and it cannot learn that
	// by watching an opaque closure mutate a struct.
	RemovesAbilities() bool

	// ContinuesAfterRemoval declares this effect part of a
	// continuous effect that STARTS in an earlier layer — the
	// layer-7b "with base power and toughness 0/1" half of "is a 0/1
	// Insect with indestructible and loses all other abilities".
	//
	// CR 613.6: an effect that has started to apply keeps applying in
	// every later layer "even if the ability generating the effect is
	// removed during this process". The engine models one printed
	// sentence as one StaticAbility per layer, so it cannot see on
	// its own that the layer-7b half and the layer-4 half are the
	// same effect — this says so. False, the default, is right for a
	// standalone ability (an anthem, a keyword grant, the printed
	// keyword synth), which simply stops existing when its source is
	// silenced in an earlier layer.
	ContinuesAfterRemoval() bool
}

// StaticAbility is the declarative shape catalog cards use to
// contribute continuous effects to the layer engine. Lives in the
// `game` package so card files (`server/internal/cards/effects/*`)
// can reference it via the existing `game` import without going
// through a separate adapter type — the package already exposes
// Card / Game / Characteristic / the Layer enums.
//
// Each `StaticAbility` becomes one `ContinuousEffect` per source
// card on the battlefield (via the CatalogStaticAbilities hook),
// bound to the source's `EnteredBattlefieldAt` timestamp. AppliesTo
// is evaluated per battlefield card on every recompute pass; Apply
// mutates the candidate's Characteristic in place.
//
// Apply receives the source card so predicates like "creatures you
// control" can read `source.Controller`, and self-exclusion
// predicates ("other Merfolk") can compare instance IDs.
//
// Added in S16 sub-PR 3.
type StaticAbility struct {
	Layer     Layer
	SubLayer  SubLayer
	AppliesTo func(target *Card, g *Game, source *Card) bool
	Apply     func(c *Characteristic, target *Card, g *Game, source *Card)

	// AttachedRestricts is the restrictions this static puts on the
	// permanent its source is attached to, as data beside Apply (#9336):
	// effects.RestrictAttached sets it. CardPurposeOf reads it into
	// Purpose.AuraRestricts, so a reader learns what a Pacifism or an
	// Arrest stops without reading its row's text.
	AttachedRestricts Restriction

	// RemovesAbilities declares this a CR 613.1f ability-removing
	// effect — Darksteel Mutation's "loses all other abilities",
	// Kenrith's Transformation's "loses all abilities", Song of the
	// Dryads' CR 305.7 land conversion. Only meaningful alongside
	// Layer6Ability.
	//
	// The engine empties Characteristic.Abilities and sets
	// Characteristic.AbilitiesRemoved on every target this applies
	// to, before Apply runs. Declare it rather than clearing the
	// slice by hand: clearing the slice removes KEYWORDS and leaves
	// every catalogued activated, triggered, mana, static and
	// replacement ability working, because those are read through
	// the Catalog* hooks at use time. Build one with
	// effects.LoseAllAbilities.
	//
	// Layer 6 is the usual home, but not the only one: CR 305.7's
	// "an effect that sets a land's subtype to a basic land type
	// removes the abilities generated from its rules text" is part
	// of the TYPE change and belongs in layer 4 (Song of the Dryads,
	// Magus of the Moon — effects.SetsBasicLandType). Declaring it in
	// the layer the rules put it in is what makes a layer-6 grant
	// survive it, which is the whole of that rule's last sentence.
	RemovesAbilities bool

	// DevotionGateColors and DevotionGateThreshold are printed metadata
	// for a God's "as long as your devotion to <colours> is less than N,
	// this isn't a creature" (CR 700.5, #6659): the colour letters ("W",
	// "BR") and N, set by the shared constructors. Read by the
	// card-purpose projection only; AppliesTo is what runs.
	DevotionGateColors    string
	DevotionGateThreshold int

	// SelfOnly declares that AppliesTo is true of no object but the
	// static's own source: a God's "isn't a creature unless your devotion
	// …" (#8383). The trigger-order check then knows the static can't give
	// a token entering the battlefield a type (boardChangesTypesLocked),
	// since that token is never the source. On a layer-7 P/T static it
	// also tells the check that evolve's comparison of two other
	// creatures can't see it (staticsReadByLocked, #8648). Leaving it
	// unset is always safe and costs a prompt. TestSelfOnlyStaticsApplyToTheirSourceOnly
	// (cards/effects) holds every declaration to it.
	SelfOnly bool

	// OwnAttackPermission declares that the static does nothing but let
	// its own source attack as though it didn't have defender (a
	// DefenderWaiver on its source alone): Thoughtbound Phantasm's "as
	// long as it has three or more +1/+1 counters" (#8493). Attack
	// legality is read only as attackers are declared (CR 508.1c), never
	// by a spell or ability resolving, so the trigger-order check does
	// not count it as rules-bearing (objectInertLocked): a counter on
	// the source is then not a rules write. Leaving it unset is always
	// safe and costs a prompt. TestOwnAttackPermissionStaticsOnlyWaive
	// TheirSourcesDefender (cards/effects) holds every declaration to it.
	OwnAttackPermission bool

	// GraveyardCDA declares a characteristic-defining ability (CR 604.3)
	// that does nothing but set its own source's power and toughness, in
	// layer 7a, from the cards in graveyards and nothing else, and never
	// sets a toughness below 1: the Tarmogoyf token's (#8617). The
	// trigger-order check then reads a token whose statics all declare it
	// as inert (tokenTemplateInert): it changes no other object, and it
	// can't enter with toughness 0 (CR 704.5f) unless something lowers
	// it. Leaving it unset is always safe and costs a prompt.
	// TestGraveyardCDAStaticsSizeOnlyTheirSource (cards/effects) holds
	// every declaration to it.
	GraveyardCDA bool

	// GraveyardCount is printed metadata for an ability word that reads
	// its controller's own graveyard (#9163): delirium's four card types
	// (CR 207.2c), threshold's seven cards. The shared constructors set
	// it (effects.DeliriumSelfPump, FraThresholdSelfPT), with the P/T the
	// static adds once the count is met. Read by the card-purpose
	// projection only; AppliesTo is what runs. TestGraveyardCountStatics
	// (cards/effects) pins the delirium and threshold statics still
	// undeclared, a count that may only fall.
	GraveyardCount GraveyardCount

	// GrowsWithGraveyards declares a layer-7 static that applies to no
	// object but its own source, reads nothing else but the cards in
	// graveyards, and never lowers power or toughness when a card is
	// added to one: Grim Flayer's delirium (#8848). A step that only
	// takes a permanent off the battlefield then can't shrink a creature
	// through it (removalMayShrinkLocked). Leaving it unset is always
	// safe and costs a prompt.
	// TestGrowsWithGraveyardsStaticsOnlyGrow (cards/effects) holds every
	// declaration to it.
	GrowsWithGraveyards bool

	// GrowsWithPermanents declares a layer-7 static that applies to no
	// object but its own source, reads nothing but the permanents on the
	// battlefield (never taps, counters, hands, libraries, graveyards, life
	// totals or the turn), and never lowers power or toughness when one
	// enters: Karn, Legacy Reforged's "greatest mana value among artifacts
	// you control" (#9494). A token entering then can't shrink its source
	// (staticsMayMoveCountLocked), and an exile can't raise it
	// (exileNeverRaisesLocked, #9122): Scion of the Wild's "the number of
	// creatures you control". Leaving it unset is always safe and costs
	// a prompt. TestGrowsWithPermanentsStaticsOnlyGrow (cards/effects) holds
	// every declaration to it.
	GrowsWithPermanents bool

	// WhileOwnCounter declares that the static applies to no object but
	// its own source, and that what it does depends on nothing but
	// whether that source has a counter of this kind on it: Arixmethes,
	// Slumbering Isle's "as long as it has a slumber counter on it, it's
	// a land" (#8616). The trigger-order check then doesn't count it as
	// rules-bearing (objectInertLocked), and a batch that could take the
	// last such counter keeps asking (lastCounterTakenLocked). Leaving it
	// unset is always safe and costs a prompt.
	// TestWhileOwnCounterStaticsReadOnlyWhetherOneIsThere (cards/effects)
	// holds every declaration to it.
	WhileOwnCounter string

	// WhileOwnCounterAtLeast refines WhileOwnCounter to a count: the
	// static depends on nothing but whether its source has at least this
	// many counters of that kind (Voice of the Blessed's "as long as it
	// has four or more +1/+1 counters on it", #8709). Zero or one is
	// WhileOwnCounter's "a counter". A batch that could carry the count
	// across it keeps asking (ownCounterThresholdCrossedLocked).
	WhileOwnCounterAtLeast int

	// AnthemWhileOwnCounter declares a static that may apply to other
	// objects, but is on or off by nothing but whether its source has at
	// least AnthemWhileOwnCounterAtLeast counters of this kind on it:
	// Beastmaster Ascension's "creatures you control get +5/+5 as long as
	// this has seven or more quest counters on it" (#10049). Unlike
	// WhileOwnCounter it says nothing about what the static reaches. The
	// trigger-order check then doesn't count an item that only puts
	// counters on the source as a rules change (counterWriteInertLocked),
	// and a batch that could carry the count across the threshold keeps
	// asking (ownCounterThresholdCrossedLocked). Leaving it unset is
	// always safe and costs a prompt.
	// TestAnthemWhileOwnCounterStaticsSwitchOnlyAtTheirCount
	// (cards/effects) holds every declaration to it.
	AnthemWhileOwnCounter        string
	AnthemWhileOwnCounterAtLeast int

	// SubtypesOnly declares that Apply changes no object's card types,
	// supertypes or all-creature-types bit, only its subtypes: Dryad of
	// the Ilysian Grove's "lands you control are every basic land type in
	// addition to their other types" (#8530), Dune Chanter's "lands you
	// control … are Deserts" (#10123). What it gives is a land type
	// (CR 205.3i), never a creature type. The trigger-order check then
	// knows the static can't make an entering token a land or a creature
	// (boardTypeChangesLocked), though it may still give one a subtype.
	// Leaving it unset is always safe and costs a prompt.
	// TestSubtypesOnlyStaticsChangeNoCardType (cards/effects) holds every
	// declaration to it.
	SubtypesOnly bool

	// AddsSubtypes declares that Apply changes no object's card types,
	// supertypes or all-creature-types bit, takes no subtype away, and
	// adds none but these: Gourmand's Talent's "artifacts you control are
	// Foods in addition to their other types", Gemcutter Buccaneer's
	// "Treasures you control are Equipment" (AreAlsoEquipment), Earl of
	// Squirrel's Squirrels (#10321). Unlike SubtypesOnly, what it adds
	// need not be a land type, so only boardTypeChangesLocked reads it: a
	// token that gains one is still the land, creature or neither it was
	// printed as (CR 205.1b), though it may gain a subtype. Leaving it
	// unset is always safe and costs a prompt.
	// TestAddsSubtypesStaticsAddOnlyTheirSubtypes (cards/effects) holds
	// every declaration to it.
	AddsSubtypes []string

	// MinManaValue declares that AppliesTo matches no object whose mana
	// value is less than this: Bello, Bard of the Brambles' "each
	// non-Equipment artifact and non-Aura enchantment you control with
	// mana value 4 or greater" (#10321). A token with no mana cost has
	// mana value 0 (CR 202.3a), so the trigger-order check knows such a
	// static can't retype one as it enters (boardTypeChangesLocked). Zero
	// declares nothing. Leaving it unset is always safe and costs a prompt.
	// TestMinManaValueStaticsReachNothingBelowIt (cards/effects) holds
	// every declaration to it.
	MinManaValue int

	// OnlyWithCounter declares that the static applies only to an object
	// with at least one counter of this kind on it: Omo, Queen of
	// Vesuva's and Bagel Valley's "each land with an everything counter on
	// it is every land type" and "each nonland creature with an everything
	// counter on it is every creature type" (#10321). A permanent that
	// enters the battlefield is a new object with no counters (CR 400.7)
	// except those it enters with (CR 614.1c), so the trigger-order check
	// knows the static can't change an entering token's type line while
	// no replacement on the board could make it enter with that kind
	// (boardTypeChangesLocked). Leaving it unset is always safe and costs
	// a prompt. TestOnlyWithCounterStaticsNeedTheCounter (cards/effects)
	// holds every declaration to it.
	OnlyWithCounter string

	// FixedPT declares a layer-7c static that adds the same fixed amount
	// to the power and toughness of the one object its source is attached
	// to, and reads nothing else: Skullclamp's "equipped creature gets
	// +1/-1" (effects.PumpAttached, #8540). Its output changes only when
	// its source does, or its source's attachment, so the trigger-order
	// check does not read a counter, a draw or a life change elsewhere as
	// one that can change it (characteristicReadConflict). Leaving it
	// unset is always safe and costs a prompt.
	// TestFixedPTStaticsAddAFixedAmountToTheirHost (cards/effects) holds
	// every declaration to it.
	FixedPT bool

	// PerObject declares a layer-7c static that adds the same fixed amount
	// to each object it applies to, and applies to an object by that
	// object's own characteristics and controller and its source's alone: a
	// lord's "other Merfolk you control get +1/+1" (effects.TribalAnthem,
	// #10216). Its output on one creature can change only when that creature
	// or its source changes, or a permanent enters or leaves (a second lord,
	// or one that changes how a token is treated), so the trigger-order
	// check does not read a write to some other creature as one that can
	// change it (characteristicReadConflict). Leaving it unset is always
	// safe and costs a prompt. TestPerObjectStaticsReadOnlyTheirObject
	// (cards/effects) holds every declaration to it.
	PerObject bool

	// ReadsCreaturesOnly declares a layer-7 static whose output, and the
	// objects it applies to, depend only on which creatures are on the
	// battlefield (their controllers, types and base power and toughness)
	// and on its source's attachment: never on taps, counters, hands,
	// libraries, graveyards, life totals, mana or the turn. Sword of the
	// Squeak's "+1/+1 for each creature you control with base power or
	// toughness 1" (#8540). The tax-batch check reads it: paying a tax by
	// tapping, drawing for one, or a spell countered by one changes none
	// of that. Leaving it unset is always safe and costs a prompt.
	// TestReadsCreaturesOnlyStaticsIgnoreTapsCardsAndLife (cards/effects)
	// holds every declaration to it.
	ReadsCreaturesOnly bool

	// KeywordBlind declares a static that reads no object's keyword
	// abilities: neither the objects it applies to nor what it gives them
	// depends on one, beyond adding a keyword its target may already have.
	// "Golems you control have first strike" (effects.TribalKeywordGrant),
	// "equipped creature gets +2/+2", Zinnia, Valley's Voice's count of
	// creatures with base power 1. The trigger-order check reads it for a
	// batch that grants keywords (trigger_keyword_grant.go, #8089): a
	// static that does not declare it might be "creatures with flying get
	// +1/+1", and the batch asks. The registry sets it on the shared
	// constructors' statics (effects.classifyKeywordBlind), and a card file
	// may set it on its own. Leaving it unset is always safe and costs a
	// prompt. TestKeywordBlindStaticsReadNoKeyword (cards/effects) holds
	// every declaration to it.
	KeywordBlind bool

	// Anthem is printed metadata for a layer-7c static that gives each
	// creature it applies to +Power/+Toughness (CR 613.4c): a lord's
	// "other artifact creatures you control get +1/+1" (#7214, ADR
	// 0242). Set by the shared anthem constructors (effects.B16Anthem,
	// TribalAnthem, LifeGatedPump, ChosenColorAnthem) and read by the
	// view only (AnthemsForEffect), which lists the creatures the
	// static reaches now so a seat can price what removing its source
	// undoes. AppliesTo and Apply are what run.
	Anthem *AnthemPump

	// GrantsKeywords is printed metadata for a layer-6 static that gives
	// each permanent it applies to one or more keywords ("each creature
	// you control with a +1/+1 counter on it has first strike", Ainok
	// Bond-Kin, #7498): the canonical tokens. Set by the shared keyword
	// constructors (effects.KeywordGrant, B16GrantKeywords) and read by
	// the view (KeywordGrantsForEffect), as Anthem is, and by the
	// trigger-order check beside a mana payment (traitStaticInPlayLocked,
	// #8508). AppliesTo and Apply are what run.
	GrantsKeywords []string

	// KeepsManaAbilities narrows RemovesAbilities to "loses all
	// abilities except mana abilities" (Blood Sun, #6246; CR 605.1a):
	// the object's own mana abilities and a layer-6 grant of mana
	// abilities only are kept, and everything else goes. Meaningful only
	// beside RemovesAbilities. See Characteristic.ManaAbilitiesKept.
	KeepsManaAbilities bool

	// CantGainAbilities is "lose all abilities and can't gain abilities"
	// (Margle, Cousin of Yargle, S8-32): a RemovesAbilities row whose
	// "can't" beats every grant whatever its timestamp (CR 101.2). The
	// row sorts after every other effect in the layer-6 bucket (its
	// timestamp reads as the latest), so a grant made later is emptied
	// all the same; the removal-before-victim order (ADR 0093 Decision 3)
	// still puts it before the effects of the sources it silences, and
	// a borrow (ADR 0155) is later than no removal of it.
	CantGainAbilities bool

	// Ignorable marks a restriction static whose effect a player may
	// ignore until end of turn (CR 116.2d, S82): an Aura's "enchanted
	// creature can't attack or block" with a price its creature's
	// controller may pay (Volrath's Curse, Lost in Thought). Its AppliesTo
	// asks Game.EffectIgnoredForEffect itself; the flag is what
	// effects.Register reads to accept the card's IgnorableEffect.
	Ignorable bool

	// ContinuesAfterRemoval declares this static the later-layer half
	// of a continuous effect that starts in an earlier layer, so
	// CR 613.6 keeps it applying after its source has been silenced.
	// See ContinuousEffect.ContinuesAfterRemoval; ADR 0067 §2.
	ContinuesAfterRemoval bool

	// SameSetAs names, by Label, an EARLIER-layer row of the same static
	// ability: this row applies to exactly the objects that row applied
	// to in this layer pass, and its own AppliesTo is not asked (CR
	// 613.6: "If an effect starts to apply in one layer and/or sublayer,
	// it will continue to be applied to the same set of objects in each
	// other applicable layer and/or sublayer"). It is for an effect whose
	// first part changes what its set's own test reads: Titania's Song's
	// "each noncreature artifact ... becomes an artifact creature" is no
	// longer "noncreature" by the time its layer-6 and layer-7b parts
	// apply, and an artifact that was already a creature when the effect
	// began in layer 4 is not in the set at all. See
	// static_outlives_source.go. The named row must be in an earlier
	// bucket and share the source and the timestamp.
	SameSetAs string

	// OutlivesSourceUntilEndOfTurn declares the row part of a static
	// ability whose effect continues until end of turn after its source
	// leaves the battlefield: Titania's Song's "If this enchantment leaves
	// the battlefield, this effect continues until end of turn." As the
	// source leaves, the engine records the rows (a ScopedEffect with
	// ScopeContinuedStatic, static_outlives_source.go) and keeps applying
	// them, with their own AppliesTo read live (CR 611.3a), at the
	// source's timestamp, until the cleanup step. Every row of the one
	// ability declares it.
	OutlivesSourceUntilEndOfTurn bool

	// OnlyDuringControllersTurn declares a layer-4 row whose AppliesTo
	// holds only during its source's controller's turn: Bello, Bard of
	// the Brambles' "During your turn, each … is a 4/4 Elemental
	// creature", Gideon Blackblade's "During your turn, this is a Human
	// Soldier creature". Data only: the layer pass reads AppliesTo as
	// ever. CreatureOnlyThisTurnForEffect reads it, so a permanent such
	// a row makes a creature is known to stop being one when the turn
	// ends (#7833, turn_creature.go).
	OnlyDuringControllersTurn bool

	// ReadsAbilities declares a layer-6 static whose AppliesTo (or
	// Apply) reads the abilities of the objects it looks at — Sephara,
	// Sky's Blade's "Other creatures you control with flying have
	// indestructible", Kwende, Pride of Femeref's "Creatures you control
	// with first strike have double strike". Flying and first strike are
	// themselves added and removed in layer 6, so such a grant depends
	// on every effect in the bucket that would add or remove the
	// ability it reads (CR 613.8a), and waits for them whatever the
	// timestamps (CR 613.8b).
	//
	// The engine finds WHICH effects it depends on by ADR 0067's trial
	// application, run for this static's rows only (ADR 0067 amendment
	// of 2026-10-23, layer_dependency.go). The declaration says only
	// that the trial is worth running: a layer-6 effect that reads no
	// ability can't depend on another in that layer, and the bucket
	// holds every lord, Equipment and grant on the board, so the trial is
	// not paid for anything that does not declare this. effects.Register
	// refuses it outside layer 6 and beside a removal or a borrow, and
	// a granted bundle can't carry it (GrantedStaticProblem).
	ReadsAbilities bool

	// ReadsBasePT declares a layer 7b static whose AppliesTo or Apply reads
	// the base power and toughness the object has by then — Andrios,
	// Roaming Explorer's "tapped creatures you control with base power and
	// toughness 4/3 have base power and toughness 16/9" (#6479). Such an
	// effect depends on every other layer 7b effect that sets base power
	// and toughness (CR 613.8a), so the bucket applies it after them
	// whatever the timestamps (CR 613.8b). A bucket with no such static pays
	// one type test per effect.
	ReadsBasePT bool

	// StartsAtCounters declares a static whose effect begins when its
	// SOURCE gets its Nth counter of a kind — Idol of False Gods' "As
	// long as this artifact has eight or more +1/+1 counters on it" —
	// and gives the effect the timestamp of that moment when it is
	// later than the source's own (#3862, ADR 0067 amendment
	// 2026-10-15). The Idol's ruling is the reason: one that lost its
	// abilities before its eighth counter has annihilator 2, one that
	// lost them afterwards does not, so the effect sorts at the eighth
	// counter, not at the Idol's entry. The condition itself stays in
	// AppliesTo; this says only when it began. The zero value is "the
	// source's own timestamp", which is every other static.
	StartsAtCounters CounterThreshold

	// GrantAbilities names the catalog ability bundles this static
	// GIVES every object it applies to (CR 113.10, ADR 0093) —
	// Cryptolith Rite's "{T}: Add one mana of any color", Chromatic
	// Lantern's the same for lands. Each name is a bundle key
	// (effects.AbilityGrant.Key, either spelling of GrantKey).
	//
	// The engine does the writing: after this static's Apply runs on a
	// target, one GrantedAbility per name is appended to the target's
	// Characteristic, with this static's source as the grantor. It is a
	// declaration rather than something Apply does itself for the
	// reason RemovesAbilities is one: the grantor has to be the effect's
	// source, and the bundle list has to be data a boot-time check can
	// read (effects.TestEveryGrantKeyResolves). Build one with
	// effects.GrantAbilities.
	//
	// Only meaningful on a Layer6Ability static; effects.Register
	// refuses it anywhere else. It may sit beside RemovesAbilities —
	// "loses all abilities and has '…'" is one effect, one timestamp
	// (ADR 0046 §2), and the removal empties the slice before the grant
	// appends to it.
	GrantAbilities []string

	// GrantsFixedBundle is the explicit opt-in a static needs to grant
	// when it is itself carried by a layer-6 grant (ADR 0093 Decision
	// 10, amendment 2026-11-10, #5402): Roar of the Fifth People's
	// chapter II, 'This Saga gains "Creatures you control have '{T}:
	// Add {R}, {G}, or {W}.'"'. GrantedStaticProblem accepts such a
	// static only when GrantAbilities names exactly ONE bundle, the
	// catalog registers it, and it carries no static of its own — so
	// the bundle it writes can grant, remove or borrow nothing, and the
	// cascade ends after two steps. Removal and borrow stay refused
	// beside it. Ignored on a static that is not carried by a grant.
	GrantsFixedBundle bool

	// Borrows declares this static a "has all activated abilities of …"
	// borrow (CR 113.10, ADR 0155): every object it applies to has every
	// activated ability — mana abilities included (CR 605.1a) — that
	// the borrow's lenders have right now. The engine reads the lenders'
	// rows and writes the lent rows in the borrow step, the last step of
	// the layer-6 bucket (borrowed_abilities.go), with this static's
	// source as the lending effect's source.
	//
	// Only meaningful on a Layer6Ability static, and alone: effects.
	// Register refuses it in any other layer, beside RemovesAbilities,
	// GrantAbilities or an Apply, and inside a granted bundle (a bundle
	// that lends abilities would put a borrow inside a borrow). Build one
	// with effects.HasActivatedAbilitiesOf. AbilityBorrow.Triggered also
	// lends triggered abilities (ADR 0155's 2026-11-05 amendment,
	// borrowed_triggers.go).
	Borrows *AbilityBorrow

	// SharesEquipmentBonuses is "<recipients> gain all bonuses conferred
	// by Equipment attached to this creature" (The Kami Knight, S82 seam
	// S10-14, #6479). The recipients are this static's AppliesTo, read
	// with this static's source as the source; Apply is not called. Each
	// Equipment attached to the source lends its equipped-creature
	// statics to the recipients, at the Equipment's own timestamp, and
	// only their bonuses: what raises power or toughness and the
	// abilities they add (shared_equipment_bonuses.go). Plain data: the
	// lent effects are built in the gather of each layer pass.
	SharesEquipmentBonuses bool

	// DependsOnHandSize declares that this ability's OUTPUT changes
	// when somebody's hand does — Psychosis Crawler's "power and
	// toughness are each equal to the number of cards in your hand".
	//
	// It is an INVALIDATION hint and nothing else: the layer engine
	// reads it to decide whether a hand-only zone move (a draw, a
	// discard, a card put into hand) has to drop the cached
	// resolution. See layerVersionBump.OnEvent.
	//
	// Declaring it is how a card whose value is not on the
	// battlefield stays correct between recomputes. The default —
	// false — is right for every ability whose inputs are permanents,
	// counters, tap state or the turn, which is all of them but one,
	// and that is why the hand is not on the unconditional bump list:
	// a hand change is the most frequent event in the game and
	// invalidating on it universally makes the recompute much hotter
	// for every table that has no such card in play.
	DependsOnHandSize bool

	// DependsOnLifeTotal is DependsOnHandSize for a life total —
	// Aettir and Priwen's "equipped creature has base power and
	// toughness X/X, where X is your life total", Serra Ascendant's
	// "as long as you have 30 or more life, this creature gets +5/+5
	// and has flying", Righteous Valkyrie's "as long as you have 7 or
	// more life than your starting life total".
	//
	// Same contract, same reason it is opt-in: a life total is not on
	// the battlefield, so no zone move, counter or tap invalidates the
	// cached resolution when it moves, and a creature sized by it
	// would keep its old size until something unrelated happened. And
	// like a hand change, a life change is frequent enough that
	// bumping on it unconditionally would make the recompute run for
	// every table in the world, including every one with no such card
	// in play. See layerVersionBump.OnEvent.
	//
	// Declared on the STATIC, not on the card, so a card with one
	// life-keyed static and three ordinary ones still only says it
	// once, and the listener's walk stops at the first hit. See
	// lifeTotalStaticIsLiveLocked.
	DependsOnLifeTotal bool

	// DependsOnAttackingStatus is DependsOnHandSize for whether a
	// permanent is ATTACKING — Ohran Frostfang's "attacking creatures
	// you control have deathtouch".
	//
	// Attacking status is not on the battlefield's shape (it doesn't
	// add, remove or move a permanent, and it isn't a counter, a tap
	// or the turn), so nothing else invalidates the cached resolution
	// when a creature is declared as an attacker, is removed from
	// combat (a control change, CR 506.4) or combat ends (CR 511.3).
	// See layerVersionBump.OnEvent's EventAttack arm and
	// invalidateLayersForAttackChangeLocked.
	//
	// Same contract as DependsOnHandSize and DependsOnLifeTotal, and
	// opt-in for the same reason: a declare-attackers step happens
	// every combat at every table, and gating the bump on this flag
	// is what keeps that free for the tables with no such card in
	// play.
	DependsOnAttackingStatus bool

	// DependsOnSpellsCast is DependsOnHandSize for whether a player
	// has cast a spell this turn — Stoic Sphinx's "This creature has
	// hexproof as long as you haven't cast a spell this turn" (#1325).
	//
	// A per-turn cast count is not on the battlefield's shape and is
	// not a counter, a tap or the turn identity itself (the turn's
	// OWN advance already bumps unconditionally, in onTurnBeganLocked
	// — that clears the tally back to zero, which is a different
	// invalidation input than a spell being ADDED to it mid-turn). So
	// nothing else invalidates the cached resolution the moment a
	// spell is cast; without this flag the Sphinx keeps hexproof
	// through the cast that should have turned it off, until some
	// unrelated event happens to invalidate.
	//
	// Same contract as DependsOnHandSize, DependsOnLifeTotal and
	// DependsOnAttackingStatus, and opt-in for the same reason: a
	// spell is cast every turn at nearly every table, and gating the
	// bump on this flag is what keeps that free for the tables with
	// no such card in play. See layerVersionBump.OnEvent's EventCast
	// arm.
	DependsOnSpellsCast bool

	// DependsOnExile is DependsOnHandSize for a card LEAVING exile —
	// Soulflayer's "if a creature card with flying was exiled with this
	// creature's delve ability, this creature has flying" (ADR 0100
	// sub-PR 2). The cards it reads are linked by object (CR 607.2q), so
	// one that leaves exile stops counting (CR 400.7), and a departure
	// that goes anywhere but the battlefield or a graveyard bumps
	// nothing else: an exiled card cast, put into a hand, or shuffled
	// into a library.
	//
	// It also covers a card ARRIVING in exile from a hand, a library or
	// the stack (ADR 0155 PR 3, #3201): a borrower that lends from the
	// cards exiled with it (Mairsil's cage from a hand) gains the rows
	// the moment the card lands.
	//
	// Same contract as the flags above, and opt-in for their reason:
	// impulse draw, foretell and adventures move cards out of exile at
	// most tables, and gating the bump is what keeps those free for the
	// tables with no such card in play. See layerVersionBump.OnEvent.
	DependsOnExile bool

	// DependsOnLibraryTop is DependsOnHandSize for the TOP CARD of a
	// library — Conspicuous Snoop's and Skill Borrower's "as long as the
	// top card of your library is …, this creature has all activated
	// abilities of that card" (ADR 0155 §8, #3202).
	//
	// The top of a library changes on a draw, a mill, a cast from the
	// top, a card put on top, a scry, a surveil and a shuffle, and the
	// last three move no card across a zone boundary, so no event names
	// them all. The flag therefore arms a WATCH rather than an event
	// arm: a pass that finds such a static on the battlefield records
	// every library's top card (libraryTopWatch), and the staleness check
	// re-runs the pass the moment one differs (libraryTopMovedLocked).
	// Opt-in for the flags' reason: a table with no such static records
	// nothing and checks nothing.
	DependsOnLibraryTop bool

	// DependsOnLibrarySize is DependsOnLibraryTop for how many cards a
	// library holds — Isleback Spawn's "as long as a library has twenty or
	// fewer cards in it" (S82 old sets batch 528). The size changes on a
	// draw, a mill, a search, a tuck and a shuffle-in, not always at the
	// top, so it shares the library watch: a pass that finds such a static
	// on the battlefield records every library's size beside its top card
	// (libraryTopWatch), and the staleness check re-runs the pass the moment
	// one differs. Opt-in for the flags' reason.
	DependsOnLibrarySize bool

	// DependsOnCalendarHour is DependsOnLibraryTop for the clock: Elvish House Party's power and
	// toughness are "equal to the current hour" (S82 gap7 f267), which changes with no game event.
	// A pass that finds such a static on the battlefield records the hour it read
	// (calendarHourWatch), and the staleness check re-runs the pass the moment the hour differs.
	// Opt-in for the flags' reason.
	DependsOnCalendarHour bool

	// DependsOnManaPool is DependsOnHandSize for a player's mana pool —
	// Omnath, Locus of Mana's "gets +1/+1 for each unspent green mana
	// you have" (#2363). The pool changes with every land tap and every
	// spell, so the bump is gated on a permanent declaring this being
	// in play; see layerVersionBump.OnEvent's mana arm and
	// manaPoolStaticIsLiveLocked.
	DependsOnManaPool bool

	// DependsOnEvents is DependsOnHandSize for a condition that is
	// "has this happened this turn" or "is this blocking" — Surveillance
	// Phantasm's "as long as you've scried or surveilled this turn"
	// (EventScry, EventSurveil), Whiplash Wordsmith's "as long as an
	// opponent was dealt noncombat damage this turn" (EventDealDamage)
	// and Sting's "as long as it's blocking or blocked by a Goblin or
	// Orc" (EventBlock). The listed kinds each bump the layer version
	// while a permanent declaring them is in play; the turn's own
	// advance already bumps unconditionally, which clears the first two.
	// EventBlock also covers the other exit of a block, combat ending or
	// a blocker leaving combat (invalidateLayersForAttackChangeLocked).
	//
	// "As long as you gained life this turn" (Tenured Concocter) lists
	// EventChangeLife, which the tally reads.
	//
	// Same contract and same reason as the flags above; the list keeps
	// a third and fourth card from needing a flag each. "During your end
	// step" lists EventStepBegan (Zurgo, Thunder's Decree): a static that
	// reads the current step has a new answer as each step begins. Only
	// these kinds are read by the listener (its EventScry, EventChangeLife,
	// EventAttack and EventStepBegan arms), so any other kind here would
	// do nothing. EventAttack is "as long as it attacked a battle this
	// turn" (War Historian, #5649), read from the turn's attack records.
	DependsOnEvents []EventKind

	// ActiveWhen is the CR 716 / 719 / 721 / 709.5 designation gate:
	// this static exists only while its source permanent has the
	// designation named — level N or greater, solved, N or more
	// charge counters, that door unlocked. The zero value is "no
	// gate", which is every static in the catalog but a handful.
	//
	// Evaluated in StaticAbilitiesForCard and nowhere else, so a
	// gated-off static is never gathered, never sorted into a bucket
	// and never applied. See designations.go and ADR 0071.
	ActiveWhen Designation

	// Zones is WHERE this static functions from (CR 113.6, #1221).
	// Nil means the BATTLEFIELD, which is every static written
	// before this field existed and nearly every static there will
	// ever be.
	//
	// The sibling of ActivatedAbilityShape.Zones (ADR 0062
	// Decision 1) and TriggeredAbility.Zones (#925), with the same
	// shape and the same default for the same reason: the dimension
	// is per-DECLARATION, because a card may print one ability that
	// works in a graveyard beside one that works on the battlefield.
	//
	// `{ZoneGraveyard}` is the Judgment incarnations — "As long as
	// Anger is in your graveyard and you control a Mountain,
	// creatures you control have haste" (CR 113.6c). A static that
	// declares the graveyard does NOT also apply from the
	// battlefield, exactly as a cycling ability does not also work
	// on one: the declared list IS the list, and Anger's printed
	// haste on the battlefield is a separate keyword on the card.
	//
	// Read by activeStaticAbilitiesLocked, which gathers the
	// battlefield walk and one narrow declared-zone walk
	// (static_zones.go) behind a boot-time index, so a table with
	// no such card in any graveyard pays one map lookup.
	//
	// effects.Register refuses a zone the gather does not walk, so a
	// declaration the engine would silently ignore fails at boot.
	Zones []ZoneKind

	// AffectsSpells declares a static whose objects are SPELLS on the
	// stack rather than permanents (CR 613.1f over a spell, ADR 0107
	// §3, #1854): Cast Through Time's "Instant and sorcery spells you
	// control have rebound". AppliesTo is asked of each spell's stack
	// card (its Controller is the spell's controller, already settled
	// by layer 2) and Apply adds to a Characteristic whose keywords the
	// stack step stamps onto the spell (spell_keywords.go).
	//
	// The battlefield pass never gathers it, so a predicate written for
	// spells cannot reach a permanent by accident. effects.Register
	// refuses one that is not a layer-6 keyword grant from the
	// battlefield: the stack step applies keywords and nothing else.
	AffectsSpells bool

	// GrantZone declares a static whose recipients are CARDS in a zone
	// other than the battlefield (CR 113.10, 613.1f, ADR 0093's
	// amendment 2026-10-13, #3233): Satoru Umezawa's "Each creature
	// card in your hand has ninjutsu {2}{U}{B}." It is a GrantAbilities
	// static, with GrantAbilities naming the bundles and AppliesTo
	// asked of each CARD in that zone; the difference is only where the
	// recipients are. Empty is the battlefield, as for every earlier
	// grant.
	//
	// The battlefield pass never gathers it, so a predicate written for
	// a hand card cannot reach a permanent by accident. The zone grant
	// step (zone_grants.go) runs after layer 2 has settled control, and
	// stamps the result on Card.zoneGranted, which the one ability-row
	// accessor reads (activatedAbilityRows), so the activation path, the
	// wire's zone_abilities and the legal-move enumerator all see the
	// row. Only ZoneHand, ZoneGraveyard and ZoneExile are walked;
	// effects.Register refuses another at boot.
	GrantZone ZoneKind

	// AffectsZones declares a layer-4 or layer-5 static whose objects
	// are NOT on the battlefield (#3862, ADR 0039 amendment 2026-10-15):
	// Mycosynth Lattice's "All cards that aren't on the battlefield,
	// spells, and permanents are colorless", Maskwood Nexus' "creature
	// spells you control and creature cards you own that aren't on the
	// battlefield", Secret Arcade's "permanent spells you control". Each
	// entry is a zone whose objects AppliesTo is asked of: ZoneStack (a
	// spell), ZoneHand, ZoneLibrary, ZoneGraveyard, ZoneExile and
	// ZoneCommand (a card). For a spell, target.Controller is the
	// spell's controller (layer 2 has settled it); for a card it is its
	// owner, which is the "you own" of the printed text (CR 108.4).
	//
	// The battlefield pass never gathers it: the permanent half of such
	// a sentence is a static of its own. The zone layer step
	// (zone_layers.go) applies these after layer 2, in layer order and
	// then timestamp order, and stamps the result on the object, where
	// the type and colour readers find it (Card.zoneLayered).
	// effects.Register refuses one outside layers 4 and 5.
	AffectsZones []ZoneKind

	// WhileCommander declares a static that also functions off the
	// battlefield, in every zone, while its card is the commander of the
	// player who is its "you" (S82 seam S11-11, #6479, CR 113.6b, 903.3):
	// The Goblin Mastermind's "As long as you control The Goblin
	// Mastermind or it's your commander, ...". On the battlefield the
	// static is gathered as any other; off it, the commander walk
	// (commander_statics.go) binds it from the card where it sits, its
	// owner (or a spell's controller) as "you". It combines with
	// AffectsZones (the half over spells and cards), never with Zones.
	// Catalog data; not persisted.
	WhileCommander bool

	// Label is this static's player-facing wording, as a stack label
	// is for a triggered or activated row: "Attacks each combat if
	// able." Shown in the art tile's static-ability chip (#2219,
	// AbilityRowsOf). Optional: a row with none is described by its
	// layer ("Power/toughness effect"). Catalog data; not persisted
	// and never read by the layer pass.
	Label string

	// Keywords names the keyword abilities this row IS, when it is one: a
	// station card's "{N+} | Flying" line (effects.ThresholdKeywords).
	// The tile's keyword chips already show those, so AbilityRowsOf
	// leaves such a row out rather than counting it twice (#2219).
	// Printed keywords are not a row at all (#4236). Catalog data; not
	// persisted and never read by the layer pass.
	Keywords []string

	// Keyword marks the row as part of a keyword ability written as rows
	// (S82 GAP12, keyword_abilities.go): the keyword's CR 702 name, lower
	// case ("max speed"), so the keyword can be lent as a unit. A static
	// has no printed text to read it off, so its constructor stamps it.
	// Catalog data; not persisted and never read by the layer pass.
	Keyword string
}

// staticContinuousEffect is the internal `ContinuousEffect` adapter
// for a `StaticAbility` bound to a source card. The recompute pass
// builds one of these per (battlefield card, declared ability) pair
// and feeds them through the layer-ordering loop.
type staticContinuousEffect struct {
	ability   StaticAbility
	source    *Card
	timestamp int64

	// live marks a source that is a permanent on the battlefield
	// RIGHT NOW, as opposed to a turn-scoped static's last-known-
	// information copy. Only a live source can be silenced by a
	// CR 613.1f ability removal: a "until end of turn" effect
	// outlived its source by construction (CR 611.2b) and nothing on
	// the board can take it back.
	//
	// A bool rather than a nil-effective test, because a ScopedStatic
	// captured its Source by value while the card was on the
	// battlefield — layer cache pointer and all — and that stale
	// cache would otherwise silence the effect forever.
	live bool

	// sameSet is this pass's CR 613.6 record (static_outlives_source.go),
	// set by bindSameSetRows on a row that declares SameSetAs and on the
	// row it names; nil everywhere else.
	sameSet *sameSetRows

	// lockedSet marks a scoped record whose affected set was locked when
	// its spell or ability resolved (CR 611.2c). CR 801.10's range was
	// applied to that set once, as it was registered
	// (registerScopedEffectLocked), so AppliesTo does not ask it again.
	// Every other effect (a static ability, a live-rule record) picks
	// its objects as the pass runs, and AppliesTo holds it to its
	// controller's range of influence there (#9146).
	lockedSet bool
}

func (e staticContinuousEffect) Layer() (Layer, SubLayer) {
	return e.ability.Layer, e.ability.SubLayer
}

func (e staticContinuousEffect) Timestamp() int64 {
	if e.ability.CantGainAbilities {
		// CR 101.2: "can't gain abilities" is later than any grant.
		return math.MaxInt64
	}
	return e.timestamp
}

func (e staticContinuousEffect) AppliesTo(target *Card, g *Game) bool {
	// CR 801.10 (#9146): an effect over every matching permanent
	// affects only those within its controller's range of influence.
	// Always true at a table without a limited range.
	if !e.lockedSet && !g.continuousEffectReachesLocked(e.source, target) {
		return false
	}
	if e.ability.SameSetAs != "" {
		// CR 613.6: the set the named earlier row began with.
		return e.inSameSet(target)
	}
	if e.ability.AppliesTo == nil {
		return false
	}
	return e.ability.AppliesTo(target, g, e.source)
}

func (e staticContinuousEffect) RemovesAbilities() bool {
	return e.ability.RemovesAbilities
}

func (e staticContinuousEffect) ContinuesAfterRemoval() bool {
	return e.ability.ContinuesAfterRemoval
}

func (e staticContinuousEffect) Apply(c *Characteristic, target *Card, g *Game) {
	if e.ability.Apply != nil {
		e.ability.Apply(c, target, g, e.source)
	}
	// ADR 0093: the declared grants, in this effect's own slot of the
	// layer-6 bucket, so a removal sorted after it empties them and one
	// sorted before it cannot reach them (CR 613.6).
	if len(e.ability.GrantAbilities) > 0 {
		var from, you uuid.UUID
		if e.source != nil {
			from, you = e.source.InstanceID, e.source.Controller
		}
		for _, key := range e.ability.GrantAbilities {
			c.GrantAbility(key, from, you)
		}
	}
}

// activeStaticAbilitiesLocked collects every continuous effect in
// play from its three sources and returns them as
// `ContinuousEffect`s bound to source pointers + timestamps:
//
//  1. Battlefield permanents — walks g.Battlefield and looks each
//     card's catalog static abilities up via the
//     CatalogStaticAbilities hook. These live exactly as long as
//     the source permanent does (CR 113.6).
//  2. Scoped statics — the floating continuous-effect registry
//     (scoped_statics.go), whose entries have no battlefield source
//     and end on a duration instead (CR 611.2).
//  3. Emblems — the S40 command-zone objects (emblem.go, #623),
//     whose abilities function where they are (CR 114.3) and which
//     nothing can remove short of their owner leaving the game.
//
// Caller must hold g.mu in write mode.
//
// The returned source pointers reference into g.Battlefield.Cards
// — safe for the duration of the recompute pass that holds the
// write lock; not safe to retain across mutations.
//
// EVERY battlefield permanent contributes, including one a CR 613.1f
// ability-removing effect is about to silence. Removal happens in a
// layer, and a layer reaches forwards only (CR 613.6): the gather
// cannot be where silencing is decided, because by the time the
// removal applies the earlier layers have already run and the rules
// do not take them back. applyBucketLocked owns the silencing, per
// layer, and ADR 0067 §2 has the rule.
//
// Until #669 this dropped a silenced source from every layer, which
// silently deleted its layer-2 control change and its layer-4 type
// change as well as its abilities — the opposite of Magus of the
// Moon's 2021-03-19 ruling, where a silenced Magus keeps turning
// nonbasic lands into Mountains.
//
// Scoped statics and emblems are never silenced. Neither has a
// battlefield source to take abilities away from: a scoped static
// outlived its source by construction (CR 611.2b), and nothing in the
// game can name an emblem at all (CR 114), so nothing on the board
// can switch either off.
func (g *Game) activeStaticAbilitiesLocked() []ContinuousEffect {
	// S32/S38: floating effects with a duration first. They are
	// gathered unconditionally — they outlive their source card, so
	// neither an empty battlefield nor a missing catalog hook can
	// switch them off. Order within this slice is irrelevant: the
	// per-bucket sort in applyLayerLocked re-orders everything by
	// timestamp (CR 613.7) before applying.
	out := g.scopedContinuousEffectsLocked()
	// #623 / CR 114.3: an emblem's abilities function in the command
	// zone. One more source list into the same gather, never a second
	// pass — see emblem.go.
	out = append(out, g.emblemContinuousEffectsLocked()...)
	// ADR 0216 §6 / CR 901.7: and a face-up plane's.
	out = append(out, g.planarContinuousEffectsLocked()...)
	// #1221 / CR 113.6c: statics that function from a zone other than
	// the battlefield — the Judgment incarnations' "as long as this
	// card is in your graveyard". One more source list into the same
	// gather, never a second pass, and behind a boot-time index so a
	// table with no such card pays one slice read. See
	// static_zones.go.
	out = append(out, g.declaredZoneStaticsLocked()...)
	// S82 seam S11-11 (#6479): and a commander's static that functions in
	// every zone while it is its owner's commander (The Goblin
	// Mastermind). See commander_statics.go.
	out = append(out, g.commanderContinuousEffectsLocked()...)
	// #1547: Hall of the Bandit Lord's "it gains haste", read off the
	// permanent's provenance — data, so it needs no catalog hook and
	// survives the snapshot. See mana_spend_rider.go.
	out = append(out, g.manaRiderContinuousEffectsLocked()...)
	// ADR 0101 / CR 122.1b: keyword counters, each a layer-6 effect at
	// its own CR 613.7c timestamp. One more source list into the same
	// gather; see keyword_counters.go.
	out = append(out, g.keywordCounterEffectsLocked()...)
	// S82 GAP8b (#6479): a primeval counter's "loses all abilities", one
	// layer-6 removal per creature carrying one; see primeval_counters.go.
	out = append(out, g.primevalCounterEffectsLocked()...)
	// CR 122.1j / 613.4c (#4500): a hone counter on an attached Equipment
	// is +1/+0 for the creature it is attached to, in layer 7c. One more
	// source list into the same gather; see hone_counters.go.
	out = append(out, g.honeCounterEffectsLocked()...)
	// #5465: base power and base toughness counters (Two by Four), each a
	// layer-7b set at the moment it was put on; see base_pt_counters.go.
	out = append(out, g.basePTCounterEffectsLocked()...)
	// ADR 0208 / CR 123.6-123.8: stickers, each in its layer at its
	// CR 613.7k timestamp. One more source list; see sticker.go.
	out = append(out, g.stickerContinuousEffectsLocked()...)
	// S7-04 (#6479): a permanent's perpetual changes, each in its layer
	// at its own timestamp. One more source list; see perpetual.go.
	out = append(out, g.perpetualContinuousEffectsLocked()...)
	// CR 701.60c (#2698): a suspected permanent has menace and can't
	// block. One more source list into the same gather; see suspect.go.
	out = append(out, g.suspectContinuousEffectsLocked()...)
	// CR 702.151b (#2639): an attached reconfigure Equipment is not a
	// creature. One more source list into the same gather; see
	// reconfigure.go.
	out = append(out, g.reconfigureContinuousEffectsLocked()...)
	// CR 702.103b (ADR 0141, #2862): a bestowed Aura is an Aura
	// enchantment and not a creature. One more source list into the
	// same gather; see bestow.go.
	out = append(out, g.bestowContinuousEffectsLocked()...)
	// CR 702.99a (#3867): a card encoded on a creature gives it cipher's
	// triggered ability. One more source list; see cipher.go.
	out = append(out, g.cipherContinuousEffectsLocked()...)
	// CR 804.2 (ADR 0250 §6): at an Emperor table every creature has the
	// deploy ability. One more source list; see emperor.go.
	out = append(out, g.deployContinuousEffectsLocked()...)
	// S82 seam S10-14 (#6479): an Equipment's bonuses lent past the
	// creature it equips (The Kami Knight). One more source list; see
	// shared_equipment_bonuses.go.
	out = append(out, g.sharedEquipmentBonusEffectsLocked()...)
	if g.Battlefield == nil || CatalogStaticAbilities == nil {
		return out
	}
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		// StaticAbilitiesForCard, not the raw hook: it is the ONE
		// place an object is turned into its statics, so a static
		// gated on a designation the permanent does not have (a
		// level-3 anthem on a level-1 Class, a 7+ P/T set on a
		// Spacecraft with five charge counters) is never gathered at
		// all. ADR 0071.
		//
		// It reads CatalogKey, not CatalogAbilityKey, and
		// deliberately: the pass resets every effective characteristic
		// to printed before it gathers, so there is nothing for the
		// removal accessor to read yet — and nothing for it to say,
		// because a removal that has not been applied in this pass has
		// not happened.
		abilities := staticAbilitiesOf(src)
		// S10-13 (ADR 0236): the effects its counters carry
		// (counter_statics.go), which are not its abilities.
		out = append(out, counterStaticEffectsOf(src)...)
		if len(abilities) == 0 {
			continue
		}
		// CR 613.7e: an Equipment's or Aura's continuous effect
		// takes a NEW timestamp when it becomes attached, not the
		// one it got when it entered the battlefield. Unobservable
		// for every card in the S24 catalog (layer 6 grants and 7c
		// modifies are both commutative), and right by construction
		// for the first 7b "set" that meets a 7c "modify".
		//
		// CR 613.7f (#1271): and it takes a new one each time it
		// turns face up or face down. layerTimestamp is the latest
		// of the three.
		ts := src.layerTimestamp()
		for _, ab := range abilities {
			// #1221 / CR 113.6: a static that declares another zone
			// does not ALSO apply from the battlefield. The declared
			// list IS the list — Anger's anthem is a graveyard clause
			// and its own haste is a separate printed keyword, so a
			// battlefield Anger giving the team haste would be the
			// card saying something it does not. One comparison per
			// ability, and the same predicate the declared-zone
			// gather asks.
			if !StaticFunctionsFromZone(ab, ZoneBattlefield) {
				continue
			}
			// ADR 0107 §3: a static over SPELLS is the stack step's
			// (spell_keywords.go), never the battlefield's.
			if ab.AffectsSpells {
				continue
			}
			// ADR 0093 amendment 2026-10-13: a static over CARDS in a
			// hand, graveyard or exile is the zone grant step's
			// (zone_grants.go), never the battlefield's.
			if ab.GrantZone != "" {
				continue
			}
			// #3862: and a static over objects off the battlefield is the
			// zone layer step's (zone_layers.go).
			if len(ab.AffectsZones) > 0 {
				continue
			}
			out = append(out, staticContinuousEffect{
				ability: ab,
				source:  src,
				// #3862: an "as long as it has N or more counters"
				// effect sorts at the moment it began, when that is
				// later (counter_thresholds.go).
				timestamp: staticTimestamp(src, ab, ts),
				live:      true,
			})
		}
	}
	return out
}

// layerOrder lists the (Layer, SubLayer) buckets in the order
// CR 613 applies them. Layers 1-6 each contribute one bucket;
// layer 7 fans out into 7a..7e. Effects are filtered to the bucket
// they belong to, sorted by timestamp, then applied in turn.
var layerOrder = []struct {
	Layer    Layer
	SubLayer SubLayer
	// has7Sub is true for 7a..7e buckets so the bucket-filter
	// matches on both Layer and SubLayer; false elsewhere.
	has7Sub bool
}{
	{Layer: Layer1Copy},
	{Layer: Layer2Control},
	{Layer: Layer3Text},
	{Layer: Layer4Type},
	{Layer: Layer5Color},
	{Layer: Layer6Ability},
	{Layer: Layer7PT, SubLayer: SubLayer7A_CDA, has7Sub: true},
	{Layer: Layer7PT, SubLayer: SubLayer7B_Set, has7Sub: true},
	{Layer: Layer7PT, SubLayer: SubLayer7C_Modify, has7Sub: true},
	{Layer: Layer7PT, SubLayer: SubLayer7D_Counters, has7Sub: true},
	{Layer: Layer7PT, SubLayer: SubLayer7E_Switch, has7Sub: true},
}

// inBucket reports whether the effect belongs to the given layer
// bucket. Layer matches always; sub-layer matches only when the
// bucket is one of the 7a..7e fan-outs (layers 1-6 ignore
// sub-layer entirely).
func inBucket(eff ContinuousEffect, l Layer, sub SubLayer, has7Sub bool) bool {
	effLayer, effSub := eff.Layer()
	if effLayer != l {
		return false
	}
	if !has7Sub {
		return true
	}
	return effSub == sub
}

// applyLayerLocked filters effects to one (sub-)layer bucket,
// sorts by timestamp, and hands the bucket to applyBucketLocked.
// Stable sort so same-timestamp effects fall in their gather order —
// matters for test determinism and for catalog cards with multiple
// statics from a single source.
//
// `bucketIndex` is the effect's position in layerOrder, which is what
// "earlier layer" and "later layer" mean everywhere below. CR 613.6
// is a statement about that ordering and nothing else.
func (g *Game) applyLayerLocked(effects []ContinuousEffect, l Layer, sub SubLayer, has7Sub bool, bucketIndex int, st *layerPassState) {
	bucket := make([]ContinuousEffect, 0, len(effects))
	for _, eff := range effects {
		if inBucket(eff, l, sub, has7Sub) {
			bucket = append(bucket, eff)
		}
	}
	if len(bucket) == 0 {
		return
	}
	sort.SliceStable(bucket, func(i, j int) bool {
		return bucket[i].Timestamp() < bucket[j].Timestamp()
	})
	g.applyBucketLocked(bucket, l, bucketIndex, st)
}

// applyOneEffectLocked applies one continuous effect across every
// battlefield card it AppliesTo, honouring CR 613.6's rule about a
// source whose abilities have already been removed in this pass.
//
// The silencing rule, once, for every layer (ADR 0067 §2):
//
//   - Before the removal's own bucket, nothing is silenced — the
//     removal has not happened, and CR 613.6 will not let it reach
//     back. This is the branch that was missing (#669): a Magus of
//     the Moon under a Kenrith's Transformation keeps turning
//     nonbasic lands into Mountains, and every layer 1-5 effect of
//     any silenced source keeps applying.
//   - IN the removal's bucket, timestamp order decides, which is
//     what `HasLostAllAbilities` already answers: two Song of the
//     Dryads each enchanting the other settle on "the earlier one
//     wins" rather than on a paradox. The exception is the one the
//     next bullet makes: an effect that started in an earlier layer
//     carries on in this one too, at its own timestamp (#3862).
//   - AFTER it, the source's effects stop — unless this effect is the
//     later-layer half of one that already started applying to this
//     object, which CR 613.6 says carries on regardless
//     (ContinuesAfterRemoval; Humility's own base 1/1 in layer 7b
//     after it has taken its own abilities away in layer 6).
func (g *Game) applyOneEffectLocked(eff ContinuousEffect, bucketIndex int, st *layerPassState) {
	// #690: an effect in the 7a or 7b bucket DEFINES the object's
	// power and toughness, and the object it applied to stops being
	// a `*` whose stats the engine cannot compute. One bool per
	// effect, read per object it applies to; see
	// Characteristic.PTDefined and Card.ToughnessIsKnown.
	definesPT := definesPowerAndToughness(eff)
	// ADR 0093 amendment 2026-10-15: a grant of a bundle that carries a
	// static is recorded with this effect's timestamp, which the
	// granted static's CR 613.7a timestamp reads (granted_statics.go).
	grants, grantor := grantKeysOf(eff)
	// #2041: a layer-4 effect loses the subtypes of any card type it
	// removes (CR 205.1a, card_type_loss.go). One interface call per
	// effect, not per object.
	effLayer, _ := eff.Layer()
	typeChange := effLayer == Layer4Type
	// CR 613.6: the objects this row applies to, for a later row of the
	// same effect that declares SameSetAs (static_outlives_source.go).
	// Nil for every other effect.
	sameSet := sameSetRecorder(eff)
	// The fast path, and it is the board almost every recompute runs
	// on: nothing in play can remove an ability, so CR 613.6 has
	// nothing to say, no source can be silenced, and the whole of the
	// bookkeeping below is provably dead. `st.track` is decided once
	// per pass from the gathered effects, so this is one bool test
	// per effect rather than per (effect, object) — which matters,
	// because this loop is the hottest in the engine.
	if !st.track {
		for i := range g.Battlefield.Cards {
			target := &g.Battlefield.Cards[i]
			if !eff.AppliesTo(target, g) {
				continue
			}
			nGrants := len(target.effective.GrantedAbilities)
			if typeChange {
				applyTypeChange(eff, target.effective, target, g)
			} else {
				eff.Apply(target.effective, target, g)
			}
			if definesPT {
				target.effective.PTDefined = true
			}
			if sameSet != nil {
				sameSet[target.InstanceID] = struct{}{}
			}
			if grants != nil {
				st.noteGrants(target, grants, grantor, eff.Timestamp())
			} else if len(target.effective.GrantedAbilities) > nGrants {
				st.noteAppendedGrants(target, nGrants, eff.Timestamp())
			}
		}
		return
	}
	src := effectSourceLocked(eff)
	silenced := src != nil && src.HasLostAllAbilities()
	removes := eff.RemovesAbilities()
	continues := eff.ContinuesAfterRemoval()
	for i := range g.Battlefield.Cards {
		target := &g.Battlefield.Cards[i]
		if !eff.AppliesTo(target, g) {
			continue
		}
		if silenced && !st.stillApplies(src, target, bucketIndex, continues) {
			continue
		}
		if removes {
			// Emptied BEFORE Apply so "has indestructible, and
			// it loses all other abilities" is one effect that
			// clears and then re-grants, in the order it is
			// printed — and so a card file cannot ship the
			// removal without the engine learning about it.
			target.effective.Abilities = nil
			// ADR 0093 Decision 3: and every ability another effect
			// granted it so far in this bucket. A grant sorted AFTER
			// this removal appends to the emptied slice and survives
			// (CR 613.6), exactly as a granted keyword does. #6246: a
			// removal that keeps mana abilities keeps a mana-only grant.
			keepsMana := effectKeepsManaAbilities(eff)
			target.effective.ManaAbilitiesKept = keepsMana && (!target.effective.AbilitiesRemoved || target.effective.ManaAbilitiesKept)
			target.effective.GrantedAbilities = keptGrantsUnderRemoval(target.effective.GrantedAbilities, keepsMana)
			// ADR 0155: and every row another object lent it. The
			// borrow step runs after the whole bucket, so this is
			// empty here; the removal's timestamp, recorded below, is
			// what keeps CR 613.6's order against a borrow.
			target.effective.BorrowedAbilities = nil
			// #1879: and every attack-target restriction it imposes
			// on itself, which is one of its own abilities (Veiled
			// Serpent's granted "can't attack unless …").
			dropSelfAttackTargetRestrictions(target.effective, target)
			target.effective.AbilitiesRemoved = true
			st.recordRemoval(target, bucketIndex)
			if l, _ := eff.Layer(); l == Layer6Ability {
				st.recordRemovalTimestamp(target, eff.Timestamp())
				target.effective.AbilitiesRemovedAt = max(target.effective.AbilitiesRemovedAt, eff.Timestamp())
			}
		}
		nGrants := len(target.effective.GrantedAbilities)
		if typeChange {
			applyTypeChange(eff, target.effective, target, g)
		} else {
			eff.Apply(target.effective, target, g)
		}
		if definesPT {
			target.effective.PTDefined = true
		}
		if grants != nil {
			st.noteGrants(target, grants, grantor, eff.Timestamp())
		} else if len(target.effective.GrantedAbilities) > nGrants {
			st.noteAppendedGrants(target, nGrants, eff.Timestamp())
		}
		if sameSet != nil {
			sameSet[target.InstanceID] = struct{}{}
		}
		st.recordApplied(src, target, bucketIndex)
	}
}

// definesPowerAndToughness reports whether an effect SETS power and
// toughness rather than moving them: CR 613.4a's
// characteristic-defining abilities (7a) and CR 613.4b's "is a 1/1"
// effects (7b). 7c modifies, 7d counts counters and 7e switches —
// all three need a number to already be there, so none of them tells
// the engine what the number is.
//
// The one reader is Characteristic.PTDefined, which the toughness
// state-based action consults through Card.ToughnessIsKnown (#690).
func definesPowerAndToughness(eff ContinuousEffect) bool {
	l, sub := eff.Layer()
	return l == Layer7PT && (sub == SubLayer7A_CDA || sub == SubLayer7B_Set)
}

// effectSourceLocked returns the LIVE battlefield permanent an effect
// was gathered from, or nil when it has none — a turn-scoped static,
// or any future effect shape that is not sourced from a permanent.
// Only a live source can have had its abilities removed.
func effectSourceLocked(eff ContinuousEffect) *Card {
	// S10-14: a lent Equipment bonus is the sharing creature's effect,
	// so a creature that lost its abilities lends nothing.
	if sb, ok := eff.(sharedBonusEffect); ok {
		return sb.sharer
	}
	sce, ok := eff.(staticContinuousEffect)
	if !ok || !sce.live {
		return nil
	}
	return sce.source
}

// findCardOnBattlefield returns the index of cardID in the
// battlefield zone, or -1 if not present. Used by snapshot-time
// helpers that need to walk per-card without re-iterating.
func findCardOnBattlefield(g *Game, cardID uuid.UUID) int {
	if g.Battlefield == nil {
		return -1
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == cardID {
			return i
		}
	}
	return -1
}

// DistinctCardTypesInAllGraveyards counts the unique card types
// across every player's graveyard. Drives Tarmogoyf-style CDAs
// (S16 sub-PR 5) — Tarmogoyf's power is the number of distinct
// card types among cards in all graveyards.
//
// Reads from each card's printedCharacteristic (the layer engine
// hasn't recomputed graveyard cards — they're not on battlefield),
// so the count reflects the printed types regardless of any
// continuous effect. Card-type set is whatever shows up in the
// "Types" slice — Artifact, Battle, Creature, Enchantment, Instant,
// Land, Planeswalker, Sorcery, Tribal/Kindred plus any future
// additions; "Token" is treated as a supertype here so a token's
// "Creature" type still counts.
//
// Caller may hold either lock (read or write). Walks every player
// graveyard once; cheap relative to a full game state.
func DistinctCardTypesInAllGraveyards(g *Game) int {
	if g == nil {
		return 0
	}
	seen := map[string]struct{}{}
	for _, p := range g.Seats {
		if p.Graveyard == nil {
			continue
		}
		for i := range p.Graveyard.Cards {
			pc := printedShared(&p.Graveyard.Cards[i])
			for _, t := range pc.Types {
				seen[t] = struct{}{}
			}
		}
	}
	return len(seen)
}

// RecomputeLayersIfStaleLocked is the entry point every mutator
// calls before it reads an effective characteristic, and the one
// ReadSnapshot calls on behalf of the snapshot path. Fast-path no-op
// when the version counters match.
//
// **Caller must hold the game's WRITE lock.** A recompute is a
// write, not a read: it reassigns Card.effective on every
// battlefield card and — since the S24 layer-2 control change —
// Card.Controller, Card.SummonedThisTurn, Card.AttackingTarget and
// Card.BlockingTarget on any permanent whose controller just moved,
// and Card.AttackingTarget on any creature attacking a planeswalker or
// battle that just stopped being one (#1387).
//
// This used to advertise itself as read-lock-safe on the strength of
// a dedicated recompute mutex. That mutex serialised recomputes
// against EACH OTHER and did nothing about a reader holding only the
// shared read lock, so every concurrent read-lock holder raced the
// pass — `Game.AutoTapForCostExcluding` (lobby /autotap) and
// `Game.ControllerOfCard` (actions authorization) both read
// Card.Controller off the battlefield from their own goroutines. A
// torn 16-byte uuid.UUID there silently attributes a permanent to
// the wrong seat. The write lock is now the serialiser, so the
// separate mutex is gone; `ReadSnapshot` upgrades rather than
// recomputing in place. Pinned by layers_concurrency_test.go.
//
// Advances lastResolvedVersion to the current layerVersion on
// completion, and bumps the recompute counter so the fast-path test
// can assert it ran exactly once.
func (g *Game) RecomputeLayersIfStaleLocked() {
	if g.layerVersion.Load() == g.lastResolvedVersion.Load() && !g.libraryTopMovedLocked() && !g.calendarHourMovedLocked() {
		return
	}
	g.recomputeLayersLocked()
}

// freshForEffectLocked brings stale layers current for an effect-API
// read of a permanent's characteristics (#4909): within one resolution a
// read sees every earlier step of it (CR 608.2), so "gets +1/+0 until end
// of turn, then deals damage equal to its power" deals the pumped power.
// A step that changes a characteristic only marks the layers stale; this
// is where the read settles them, so a resolution of several steps pays
// for at most one pass per read that follows a change.
//
// It recomputes only while a resolution is open (resolution_pause.go:
// from the moment an item begins to resolve until its CR 704.3
// boundary, so the steps after a prompt's answer are covered too), only
// for a caller holding the WRITE lock (a recompute is a write; a
// read-lock holder keeps reading what ReadSnapshot settled),
// and never from inside a layer pass, whose own AppliesTo predicates
// read cards through the same functions. Outside a resolution the reads
// are what they always were: the next settle point brings them current.
//
// Reports whether a pass ran.
func (g *Game) freshForEffectLocked() bool {
	if !g.resolutionOpen || g.layerPassing || !g.mu.writeHeld() {
		return false
	}
	before := g.recomputeCount.Load()
	g.RecomputeLayersIfStaleLocked()
	return g.recomputeCount.Load() != before
}

// maxControlResettlePasses bounds the extra layer walks one recompute
// makes after a control change (#9007).
const maxControlResettlePasses = 3

// recomputeLayersLocked is the unconditional recompute. Always runs
// end-to-end; advances lastResolvedVersion on completion.
//
// One layer pass (layerPassLocked) is:
//  1. For each battlefield card, reset effective = printed.
//  2. Collect active continuous effects from every static ability
//     on the battlefield via the CatalogStaticAbilities hook.
//  3. For each (Layer, SubLayer) bucket in CR 613 order: filter
//     effects to that bucket, sort by source timestamp ascending,
//     apply each effect across every battlefield card it AppliesTo.
//
// One pass is all of it. S24 used to run the pass repeatedly to a
// fixed point so it could learn which permanents to hold OUT of the
// gather; #669 deleted that, because holding a silenced source out of
// the gather is what broke CR 613.6 in the first place. A removal is
// applied in its own layer and reaches forwards only, so the single
// walk of layerOrder already knows everything the second walk used to
// discover.
//
// Caller must hold g.mu in write mode — the pass writes
// Card.effective on every battlefield card and, via
// materialiseControlLocked, Card.Controller on any permanent layer 2
// moved. The recompute counter bumps on every call so the fast-path
// test can assert it ran exactly once.
func (g *Game) recomputeLayersLocked() {
	g.recomputeCount.Add(1)
	// #4909: a read the pass reaches (its gather, its sweeps, the
	// control changes it emits) must not start another pass.
	wasPassing := g.layerPassing
	g.layerPassing = true
	defer func() { g.layerPassing = wasPassing }()
	// S38 (ADR 0063): a "for as long as ~" duration is a condition
	// the board can falsify at any moment — the source dies, it is
	// flickered into a new object (CR 400.7), its controller changes
	// — and every one of those bumps the layer version, so the top of
	// the recompute is the one place that is guaranteed to run
	// afterwards. The sweep bumps the version again when it drops
	// anything, and the store at the end of this function picks that
	// up, so a pass that ends an effect settles in one go rather than
	// looping.
	g.ClearExpiredScopedStaticsLocked()
	// #1593: layer 1's duration copies are materialised onto the
	// printed baseline BEFORE the pass, so layers 2-7 run on their
	// result (CR 613.1a). See duration_copy.go.
	g.materialiseDurationCopiesLocked()
	// ADR 0160: layer 3's exchanged text boxes, after layer 1 and
	// before the pass, whose static gather reads the key they decide.
	g.materialiseTextBoxesLocked()
	// ADR 0160's 2026-10-15 amendment: and the changed words, which the
	// pass's baseline translates.
	g.materialiseTextWordsLocked()
	g.layerPassLocked()
	changed := g.materialiseControlLocked()
	// #9007, CR 613.1: a static in a later layer that counts what its
	// controller controls (Broodstar's artifacts, "creatures you
	// control") read Card.Controller during the walk above, before
	// layer 2's answer was written back. When control moved, walk again
	// over the settled controllers, so the state-based check that runs
	// on this pass's output sees the new sizes (CR 704.3). The scoped
	// sweep goes again too: a "for as long as you control" duration
	// reads the same field. A control change that itself depends on
	// control could flip back and forth, so the walk is bounded; the
	// EventControlChanged bump after the store still covers anything
	// left over.
	for again := 0; len(changed) > 0 && again < maxControlResettlePasses; again++ {
		g.ClearExpiredScopedStaticsLocked()
		g.layerPassLocked()
		more := g.materialiseControlLocked()
		if len(more) == 0 {
			break
		}
		changed = append(changed, more...)
	}
	// ADR 0104: layer 2 for the SPELLS on the stack — the same
	// setController records, pinned to stack objects, materialised onto
	// StackItem.Controller. After the battlefield so an exchange of a
	// spell and a permanent lands both halves in one pass.
	spellChanged := g.stackControlPassLocked()
	// ADR 0107 §3: then layer 6 for the spells — the keywords a pinned
	// record or a static over spells gives them (spell_keywords.go).
	// After layer 2, because "spells you control" reads the controller
	// it settled (CR 613.1).
	g.stackKeywordPassLocked()
	// ADR 0093 amendment 2026-10-13: and layer 6 for the CARDS in a hand,
	// a graveyard or exile — "each creature card in your hand has
	// ninjutsu" (Satoru Umezawa). After layer 2 for the same reason: the
	// "you" of a static reads the controller the pass just settled.
	g.zoneGrantPassLocked()
	// #3862: and layers 4 and 5 for every object off the battlefield —
	// Mycosynth Lattice's colourless cards and spells, Maskwood Nexus'
	// every-type creature cards (zone_layers.go). After layer 2 for the
	// same reason as the two steps above.
	g.zoneLayerPassLocked()
	// #1313: untap holds end with their CR 611.2b duration, and the
	// board those durations read — who controls the source, whether it
	// is still here — is settled only now, after layer 2 has been
	// materialised. Sweeping here rather than with the scoped statics
	// at the top of the pass is what lets the pass that moves control
	// of a Dungeon Geists also end its hold, so a control change that
	// is undone before the next pass cannot revive it. Holds are not
	// layer inputs, so this does not touch the layer version.
	g.sweepUntapHoldsLocked()
	// S82 #5458: a delayed trigger owed "for as long as" a condition
	// holds (Giant Oyster's draw-step counter) ends with it, for the
	// untap holds' reason.
	g.sweepEndedForAsLongAsDelayedTriggersLocked()
	// CR 702.95e (#5675): a pair ends when either creature changes
	// controller, stops being a creature or leaves the battlefield, and
	// all three are settled only now. Swept here for the untap holds'
	// reason: the pass that breaks a pair also ends it, so a control
	// change undone before the next pass cannot bring it back.
	unpaired := g.sweepBrokenPairsLocked(changed)
	// ADR 0155 §8: the library tops this pass read, while something
	// reads them (library_top_watch.go).
	g.armLibraryTopWatchLocked()
	g.armCalendarHourWatchLocked()
	g.lastResolvedVersion.Store(g.layerVersion.Load())
	// ADR 0109 §3: a duration that compares powers (Old Man of the Sea)
	// reads this pass's OUTPUT, which the sweep at the top of it could
	// not see. When one has stopped holding, the version is bumped AFTER
	// the store, so the next read runs a pass whose sweep ends it — the
	// same "bump after the store" the attack rewrite below uses. That
	// pass finds the record gone and settles.
	if g.powerConditionsFailLocked() {
		g.layerVersion.Add(1)
	}
	// #5675: the pass above still gave a pair the sweep ended its
	// "as long as it is paired" abilities. Bumped after the store for
	// the same reason: the next read runs a pass that finds no pair to
	// end and settles.
	if unpaired {
		g.layerVersion.Add(1)
	}
	// #1387 (ADR 0045 Decision 37): CR 506.4's type clause. An
	// attacked permanent this pass left as neither a planeswalker nor
	// a battle is removed from combat, and its attackers attack nothing
	// from here on, so a type that comes back later in the combat does
	// not bring the attack back with it. AFTER the store, unlike the
	// control-change door inside materialiseControlLocked: the rewrite
	// bumps the layer version when an attacking-status static is live
	// (invalidateLayersForAttackChangeLocked), and a bump made before
	// the store would be swallowed by it. The rewrite changes no type,
	// so the pass that bump asks for finds nothing to rewrite and
	// settles.
	g.removeTypeLostAttackTargetsLocked()
	// #930: the control deltas are EMITTED here, after the store, and
	// not from inside the walk that found them. EmitEvent dispatches
	// to the listeners synchronously — the trigger harvester among
	// them — and a harvested trigger reads the board, which can send
	// it back through RecomputeLayersIfStaleLocked. Emitting before
	// the store would make that a re-entrant recompute in the middle
	// of a pass whose results are half-written; emitting after it
	// finds the cache clean and returns, and anything a listener
	// invalidates is picked up by the next pass exactly as any other
	// mutation is. See emitControlChangesLocked.
	g.emitControlChangesLocked(changed)
	g.emitSpellControlChangesLocked(spellChanged)
}

// layerPassLocked runs one complete CR 613 application over the
// battlefield. Caller must hold g.mu in write mode.
func (g *Game) layerPassLocked() {
	g.layerPassWithLocked(nil)
}

// layerPassWithLocked is the pass with `extra` effects applied beside
// the gathered ones, in their timestamp places. The real pass has none;
// the entry look-ahead (entry_lookahead.go) passes the records pinned to
// a resolving spell, which CR 400.7a carries onto the permanent it
// becomes.
func (g *Game) layerPassWithLocked(extra []ContinuousEffect) {
	// #4909: see freshForEffectLocked. A dry run swaps the battlefield
	// for its own slice, so a recompute inside it would write there.
	wasPassing := g.layerPassing
	g.layerPassing = true
	defer func() { g.layerPassing = wasPassing }()
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			// S24 layer 2: capture the control baseline on the first
			// recompute after this permanent entered. Lazy rather
			// than stamped at every write site because all ~15 sites
			// that assign Card.Controller do so as a permanent
			// ENTERS, and every entry bumps the layer version — so
			// this runs before anything can observe a layer-2 value,
			// and MoveCard clearing the field on exit is what makes
			// a re-entry re-capture.
			if c.BaseController == uuid.Nil {
				c.BaseController = c.Controller
			}
			// Fresh, not the printed cache: the pass below writes this
			// baseline in place (printed_cache.go).
			printed := printedFresh(c)
			// Layer 3 (CR 612.2): the type line's and the printed
			// keywords' changed words, on the baseline, before any
			// layer-4 or layer-6 effect can add a word that is not text
			// (CR 612.3). A face-down permanent has no text to change.
			if !c.faceDownPermanent() {
				c.TextWords.applyToBaseline(&printed)
			}
			c.effective = &printed
			// #3862: a permanent has no zone layer stamp, whatever
			// route brought it here (zone_layers.go).
			c.zoneLayered = nil
		}
	}
	effects := g.activeStaticAbilitiesLocked()
	if len(extra) > 0 {
		effects = append(effects[:len(effects):len(effects)], extra...)
	}
	// CR 613.6: a row that reuses an earlier row's set is wired to it
	// for this pass (static_outlives_source.go).
	effects = bindSameSetRows(effects)
	st := newLayerPassState(effects)
	for i, b := range layerOrder {
		g.applyLayerLocked(effects, b.Layer, b.SubLayer, b.has7Sub, i, st)
		if b.Layer == Layer7PT && b.SubLayer == SubLayer7B_Set {
			// CR 208.4b: what the pass holds now is each permanent's
			// base power (Card.BasePower).
			g.recordBasePowerLocked()
		}
		if b.Layer == Layer4Type {
			// S10-02: two creature types a player treats as the same,
			// once every type-changing effect has applied
			// (type_equivalence.go).
			g.applyTypeEquivalencesLocked()
		}
		if b.Layer == Layer6Ability {
			// #1651: "can't have" beats every grant in the bucket,
			// whatever its timestamp (CR 101.2). See cant_have.go.
			g.enforceCantHaveLocked()
			// S82 GAP8b: a primeval counter's "can't gain abilities"
			// (primeval_counters.go), after every grant and borrow.
			g.stripPrimevalLocked()
			// #2562, #3784 (ADR 0093 Decision 10, amended): the layer-7
			// statics layer 6 just granted, which the gather above could
			// not see. The layer-6 ones joined the bucket itself. See
			// granted_statics.go.
			if granted := g.grantedStaticEffectsLocked(st); len(granted) > 0 {
				effects = append(effects[:len(effects):len(effects)], granted...)
			}
		}
	}
	// S8-32: "can't be anything other than N/M" over the whole of layer
	// 7 (pt_lock.go), before anything below reads a power.
	g.foldPTLockLocked()
	// S9-21: The Judge of Height's "+1/+0 for each creature it's taller
	// than" reads every creature's toughness (height_power.go).
	g.foldHeightPowerLocked()
	// #1650: a restriction over a live rule reads the finished
	// characteristics, so it is applied once every layer has run.
	g.foldRuleScopedRestrictionsLocked()
	// CR 702.98a (#1556): unleash's "can't block as long as it has a
	// +1/+1 counter on it", read off the finished ability list.
	g.foldUnleashLocked()
	// CR 702.147a (#2650): decayed's "can't block".
	g.foldDecayedLocked()
	// CR 701.60c (#2737): a suspected permanent's granted "can't block".
	g.foldSuspectedCantBlockLocked()
	// #4678: "can't attack or block unless its power is N or greater",
	// read off the finished power (CR 613.11).
	g.foldPowerFloorLocked()
	// #6098: "creatures ... with power less than ~'s power are goaded",
	// read off both finished powers (CR 613.11).
	g.foldPowerGatedGoadsLocked()
	// "Creatures without flying or islandwalk can't attack": read off the
	// finished ability list, like the folds above.
	g.foldAttackNeedsKeywordLocked()
	// S82 S9-20: "modified" (Louvaq, the Aberrant), read off the
	// finished characteristics (modified.go).
	g.foldModifiedLocked()
	// #10098: each permanent's composite ability key, once its grants
	// are final (ability_key_stamp.go). Last, after every fold.
	g.stampAbilityKeysLocked()
}

// recordBasePowerLocked stamps every permanent's power as it stands
// after layer 7b onto Card.basePower: the base power CR 208.4b names,
// which the later 7c to 7e buckets and the counters read on top of it
// leave alone. Run once per pass, between those buckets.
//
// Caller holds g.mu in write mode (the layer pass).
func (g *Game) recordBasePowerLocked() {
	if g.Battlefield == nil {
		return
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.effective != nil {
			c.basePower = c.effective.Power
			c.baseToughness = c.effective.Toughness
		}
	}
}

// materialiseControlLocked copies layer 2's output back onto
// Card.Controller — the step that makes a control-changing effect
// visible to the rest of the engine.
//
// The alternative was a Card.EffectiveController() accessor and a
// sweep of every read site. There are ~385 of them, roughly 150 of
// which are `target.Controller == source.Controller` inside
// individual catalog card files; a partial sweep would have produced
// an engine where a Mind Controlled creature attacks for its new
// controller but is still pumped by its old one's Glorious Anthem.
// Materialising means every read site is right without being
// touched, and the same pattern ADR 0034 already uses for the flat
// printed face fields ("the MATERIALISATION of Faces[ActiveFace]").
//
// A control change is more than a field assignment, so the two
// CR consequences ride with it:
//
//   - CR 302.6 — the permanent has summoning sickness under its new
//     controller until their next untap step. It is set rather than
//     cleared, so a hasty creature is still hasty (HasSummoningSickness
//     reads the keyword at read time).
//   - CR 506.4 — a permanent that changes control is removed from
//     combat. Declaration AND announcement, through
//     `removeFromCombatLocked`: clearing `AttackingTarget` alone left
//     the creature marked as already-announced for this combat, so
//     its next attack declaration fired no trigger (#871).
//
// Both fire only on an actual delta, so a recompute that changes
// nothing touches nothing. The third consequence is the EVENT
// (#930), and it is the one thing this step does not do itself: the
// deltas are returned by value for `recomputeLayersLocked` to emit
// once the pass is over, because emitting mid-walk would dispatch
// listeners against a half-applied board and hand a *Card into a
// harvester whose Build may reallocate the battlefield slice — the
// hazard `commitAttackDeclarationLocked` collects by value to avoid.
//
// Caller holds g.mu in write mode. This is the step that made the
// layer engine's lock contract load-bearing: Card.Controller is read
// all over the engine under the READ lock, so writing it needs
// exclusivity, not the shared lock the recompute used to run under.
func (g *Game) materialiseControlLocked() []controlChange {
	if g.Battlefield == nil {
		return nil
	}
	var changed []controlChange
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.effective == nil || c.effective.Controller == uuid.Nil {
			continue
		}
		if c.effective.Controller == c.Controller {
			continue
		}
		changed = append(changed, controlChange{
			card:             c.InstanceID,
			from:             c.Controller,
			to:               c.effective.Controller,
			source:           c.effective.ControlSource,
			effectController: c.effective.ControlEffectController,
		})
		c.Controller = c.effective.Controller
		g.passFaceDownLookLocked(c, changed[len(changed)-1].from)
		c.SummonedThisTurn = true
		// ADR 0108 §5: a control change is "came under your control"
		// (CR 702.30a), stamped with the new controller's upkeep count.
		c.ControlledSinceUpkeep = g.upkeepsBegunForLocked(c.Controller)
		// ADR 0114 §3, CR 701.54a: a Ring-bearer stays one "until
		// another player gains control of it". The new controller's
		// own later temptation may choose it.
		c.RingBearer = false
		g.removeFromCombatLocked(c)
		// #1376: CR 506.4 removes an ATTACKED planeswalker or battle
		// from combat on a control change too, and its attackers then
		// attack nothing (CR 506.4c) — no damage to it or to its new
		// controller, and blockable only by the player who was
		// defending it. Not inside removeFromCombatLocked, whose other
		// caller is regeneration: CR 701.19a removes a regenerating
		// permanent from combat only if it is an attacking or blocking
		// CREATURE, so an attacked walker that regenerates stays
		// attacked.
		g.removeAttackedFromCombatLocked(c.InstanceID)
	}
	return changed
}

// BumpLayerVersionForTest bumps the layer-engine invalidation
// counter from outside the package so tests can prove the
// fast-path / recompute behaviour without wiring real listener
// events. Production callers use the listener pipeline (sub-PR 2).
//
// Atomic — safe to call under the game's read or write lock.
func (g *Game) BumpLayerVersionForTest() {
	g.layerVersion.Add(1)
}

// RunStateChecksForTest runs the CR 704.3 priority boundary (which also
// runs ADR 0107 §6's owed prevention follow-ups) from outside the
// package, for a test that deals damage directly rather than through a
// resolution.
func (g *Game) RunStateChecksForTest() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.runStateChecksLocked()
}

// LayerRecomputeCountForTest returns the number of times the layer
// engine has run a full recompute pass since game start. Used by
// the fast-path regression test (exit criterion #10).
func (g *Game) LayerRecomputeCountForTest() uint64 {
	return g.recomputeCount.Load()
}

// CommanderIdentityForTest is the exported wrapper around the
// unexported commanderIdentityFor for cross-package tests
// (effects/tarmogoyf_test.go's regression guard for the S15→S16
// proxy replacement). Reads the commander's effective colors via
// the layer engine, falling back to the printed-cost proxy when
// effective is empty. Returns the COLOURS only; the tri-state that
// says what an empty list means (CR 903.4f, #844) stays inside the
// package, where the one narrowing function reads it.
func CommanderIdentityForTest(g *Game, p *Player) []string {
	return commanderIdentityFor(g, p).Colors
}

// layerTimestamp is the CR 613.7 timestamp this permanent's OWN
// continuous effects are ordered by: the LATEST new timestamp it has
// received — entering the battlefield (CR 613.7d), becoming attached
// (CR 613.7e, Card.AttachedAt), or turning face up or face down
// (CR 613.7f, Card.FaceTurnedAt, #1271).
//
// The latest rather than a fixed precedence, because each of the three
// is the same statement — "the permanent receives a new timestamp" —
// and a later one supersedes an earlier one whichever kind it is. A
// morph that was equipped and then turned face up sorts at the turn;
// an Aura moved onto a new host after turning up sorts at the move.
func (c *Card) layerTimestamp() int64 {
	return max(c.EnteredBattlefieldAt, c.AttachedAt, c.FaceTurnedAt)
}
