package game

import "github.com/google/uuid"

// characteristic.go is the S16 layer-system foundation: a mutable
// snapshot of a card's effective characteristics post-layer
// resolution. The wire ships effective values; the engine's rules
// logic that needs printed values (mana cost, owner) reads off the
// Card directly.
//
// Characteristic is INTENTIONALLY a flat struct of value types — the
// layer engine recomputes from scratch on every relevant event
// (XMage / Forge style) so cheap copying matters more than sharing.
// One Characteristic per battlefield card per recompute cycle.
//
// Sub-PR 1 ships the type + the printed-characteristic accessor;
// sub-PR 3 wires the layer engine to populate it. Until then
// Card.Effective() returns the printed characteristic verbatim — the
// wire shape is unchanged.

// Characteristic is the post-layer-resolution view of a single card's
// gameplay-relevant fields. Mirrors the subset of Card fields that
// continuous effects can change (CR 613 layers 1-7); does NOT carry
// fields that are immutable per-instance (Owner, InstanceID,
// ScryfallID) or that belong to other engine subsystems (Counters
// is on Card; Tapped is on Card).
//
// Power / Toughness / Types / Subtypes / Supertypes / Colors /
// Abilities / Name are the only fields that get layered. New
// layer-touching fields land here as the catalog grows. Loyalty is
// NOT here — it lives in Card.Counters["loyalty"] as a counter, not
// a layered characteristic (CR 121 / 613 distinction).
type Characteristic struct {
	Power      int
	Toughness  int
	Types      []string
	Subtypes   []string
	Supertypes []string
	Colors     []string
	Abilities  []string
	Name       string

	// AllCreatureTypes records that this object is every creature
	// type (CR 702.73a). It is a LAYER 4 TYPE FACT and it lives here,
	// next to Subtypes, rather than as the `changeling` keyword in
	// Abilities, which is where it used to live.
	//
	// The keyword was only ever storage — "every creature type" as
	// ~345 entries in Subtypes would make the wire type line
	// unreadable and every subtype loop quadratic — but storage in
	// the ability list leaked into the rules answer in both
	// directions (#670):
	//
	//   - a layer-6 ability removal emptied Abilities and with it
	//     deleted a layer-4 type fact, which is exactly what
	//     Maskwood Nexus' 2021-02-05 ruling says must NOT happen
	//     ("If an effect causes a creature with changeling to lose
	//     all abilities, it will remain all creature types … because
	//     changeling applies before the effect that removes it");
	//   - a later layer-4 subtype SET left the keyword behind, so a
	//     Kenrith's Transformation newer than the Nexus produced an
	//     Elk that was still every creature type.
	//
	// Both fall out for free now: the flag is cleared and re-set
	// inside layer 4 in timestamp order (SetSubtypes clears it, a
	// grant sets it), and layer 6 cannot see it.
	//
	// Printed changeling seeds it in printedCharacteristic — CR
	// 702.73a is a characteristic-defining ability, so CR 613.2
	// applies it before any other layer-4 effect, which is what
	// seeding the layer-0 baseline means in this engine. The keyword
	// stays in Abilities as the PRINTED source of the flag and as the
	// client's badge; nothing but the projection reads it.
	AllCreatureTypes bool

	// AllNonlegendaryCreatureNames records that this object has "all
	// names of nonlegendary creature cards in addition to its name"
	// (Spy Kit, #6257): a LAYER 3 name fact (CR 612, the layer a name is
	// changed in), kept as a flag for the reason AllCreatureTypes is —
	// thousands of names would not fit in Name. Name stays its own name.
	// The name readers (CardNameMatches, PermanentHasName, the legend
	// rule) ask it through HasAllNonlegendaryCreatureNames and the
	// card-database hook NonlegendaryCreatureCardName (all_names.go). A
	// later name SET clears it (CR 612.8: "loses any names it had").
	AllNonlegendaryCreatureNames bool

	// AllCardNames records that this object "has all card names"
	// (Omnipresent Impostor, S82 GAP11 S11-14): every name in the Oracle
	// card reference (CR 201.2a, 612.7's shape), a LAYER 3 flag for the
	// reason AllNonlegendaryCreatureNames is one. Name stays its own name.
	// Read through HasAllCardNames, NamesShared and the readers in
	// all_card_names.go; a later name SET clears it (CR 612.8).
	AllCardNames bool

	// SourceManaValue, SourceManaValueKnown and SourceRingBearer are
	// facts about a protection SOURCE (CR 702.16a), not characteristics
	// a layer computes: the source's mana value (CR 202.3) and whether
	// it is its controller's Ring-bearer (CR 701.54e). They are written
	// only by the source-snapshot builders (SourceCharacteristics,
	// lastKnownSourceCharacteristics) and read only by
	// ProtectionQuality.Matches; the layer pass never sets them and
	// sameCharacteristic ignores them. #2181, #2145.
	SourceManaValue      int
	SourceManaValueKnown bool
	SourceRingBearer     bool
	// SourceIsPermanent says the source is a permanent on the battlefield
	// (or was, for a last-known source) rather than a spell: "protection
	// from noncreature permanents" reads it (#4307).
	SourceIsPermanent bool
	// SourceIsSpell says the source is a spell (on the stack, being cast, or
	// a copy of one) rather than an ability or a permanent: "protection from
	// spells that are one or more colors" reads it (Emrakul, the Aeons Torn).
	SourceIsSpell bool
	// SourceCastThisTurn says the source is a permanent whose spell was
	// cast this turn (CastProvenance.CastThisTurn, PermanentInfo.
	// CastThisTurn for a departed one): "protection from permanents that
	// were cast this turn" reads it (Emrakul, the World Anew, #6098).
	// Written only by the source-snapshot builders, like the facts above.
	SourceCastThisTurn bool `json:"-"`
	// SourceModified says the source is a permanent that is "modified"
	// (modified.go, Louvaq, the Aberrant): "protection from modified
	// creatures" reads it. Written only by the source-snapshot builders.
	SourceModified bool `json:"-"`
	// SourceCounters are the counters on a permanent source (#6149):
	// "protection from permanents with corruption counters on them" reads
	// it. Written only by the source-snapshot builders, like the facts
	// above, and never serialized: a source snapshot is built when a
	// protection check is made and never stored, and a departed permanent's
	// record keeps its counters in PermanentInfo.Counters.
	SourceCounters map[string]int `json:"-"`
	// SourcePrinted is the printing's facts of the source card (Card.Printed,
	// S7-10, PermanentInfo.Printed for a departed permanent): "protection from
	// black borders", "from watermarks" and "from odd collector numbers"
	// (Knight of the Kitchen Sink, S82 gap7 f168) read it. Written only by the
	// source-snapshot builders, like the facts above; nil for a source with no
	// printing (a token, a copy of a card, an ability of one), which matches
	// none of those qualities. Never serialized and never mutated.
	SourcePrinted *PrintedFacts `json:"-"`
	// SourceRollsDie says the source's rules text lets a player roll a die
	// (OracleFacts.RollsDie, S8-12): "protection from die rolls" (Proper
	// Laboratory Attire) reads it. SourceHybridCost says its mana cost has
	// a hybrid symbol (CR 107.4e): "protection from hybrid mana" (Tinfoil
	// Helm). Written only by the source-snapshot builders, like the facts
	// above; never serialized.
	SourceRollsDie   bool `json:"-"`
	SourceHybridCost bool `json:"-"`
	// SourceArtTagged and SourceArtTags are what the source's artwork shows
	// (Card.PrintedArtShows' answer, for the face that is up, or as a
	// departed permanent last had it): "protection from loose lips" (Knight
	// of the Kitchen Sink, "nothing with an open mouth in its artwork", S82
	// GAP9 Q25 b) reads them. A token is judged by its own art
	// (token_art_tags.go). Written only by the source-snapshot builders, like
	// the facts above; never serialized and never mutated.
	SourceArtTagged bool     `json:"-"`
	SourceArtTags   []string `json:"-"`

	// AbilitiesRemoved records that a CR 613.1f ability-removing
	// continuous effect ("loses all abilities", "is a colorless
	// Forest land") applied to this object in layer 6.
	//
	// It is NOT derivable from `Abilities` being empty. That slice
	// holds keywords, and a vanilla bear has none of those while
	// still having every activated, triggered, mana and static
	// ability its card prints. The engine reads printed abilities
	// out of the catalog at USE time through the Catalog* hooks, so
	// the layer engine needs somewhere to say "stop asking" — this
	// is that place, and game.CatalogAbilityKey is the accessor that
	// reads it.
	//
	// Timestamps (CR 613.7) are not needed to read it. Printed
	// abilities are part of the object and are removed by any
	// removal effect that applies to it, whenever either arrived;
	// granted KEYWORDS ride in `Abilities` and are governed by the
	// layer-6 bucket's timestamp sort, which clears the slice in the
	// removal's slot and lets a later grant append after it. The one
	// exception is a granted WARD, which is never written onto the
	// creature, so the sort can't order it: AbilitiesRemovedAt below
	// is for that.
	//
	// Since ADR 0093 it means "its OWN abilities are gone" — printed,
	// copy-granted (CR 707.9a) and token-template — and not "it has no
	// abilities": a layer-6 grant sorted after the removal survives in
	// GrantedAbilities below, and every reader keeps that half.
	AbilitiesRemoved bool

	// AbilitiesRemovedAt is the CR 613.7 timestamp of the latest LAYER-6
	// removal that applied to this object, 0 for none. Only
	// GrantLostToAbilityRemovalForEffect reads it (#9402). A layer-4
	// removal (CR 305.7) is not recorded: it applies before every grant.
	// Bookkeeping of the layer pass, not a characteristic, so the CR 613.8
	// probe ignores it (sameCharacteristic) and it is never serialized: a
	// restore recomputes the layers, and this with them.
	AbilitiesRemovedAt int64 `json:"-"`

	// IntrinsicLandManaRemoved records that a layer-6 effect took away the
	// mana abilities a land's basic land types give it (CR 305.6), as
	// Toxicrene's "all lands ... lose all other abilities" does to a Forest
	// whose type it leaves alone (CR 613.1f). AbilitiesRemoved alone leaves
	// them, because CR 305.7's own removal is the half of a land-type change
	// that arrives with the new type's abilities; an effect that removes
	// abilities without changing types sets this too, from its Apply. A
	// layer-6 grant still survives it. Additive, S82 GAP batch 192 (#5948).
	IntrinsicLandManaRemoved bool `json:",omitempty"`

	// ManaAbilitiesKept records that the ability removal that applied to
	// this object keeps its mana abilities (#6246): Blood Sun's "All
	// lands lose all abilities except mana abilities" (CR 613.1f, CR
	// 605.1a). AbilitiesRemoved is set as for any removal, so every other
	// own ability is gone; the declared mana rows answer as before
	// (untaxedManaAbilityRows), and a layer-6 grant that adds only mana
	// abilities survives the removal. A later removal that keeps nothing
	// clears it, and one that keeps mana never restores what an earlier
	// one took (removeAbilitiesLocked). Additive.
	ManaAbilitiesKept bool `json:",omitempty"`

	// RemovedOwnAbilities are the individual catalog rows of this
	// object's OWN definition that a layer-6 effect switched off, one
	// at a time (CR 613.1f, ADR 0106 amendment of 2026-10-07, #1859):
	// Glittering Lion's "this creature loses 'Prevent all damage that
	// would be dealt to this creature.'". Each entry is a slot of the
	// card's definition and the row's index in the FULL declared list of
	// that slot, so a designation gate opening does not renumber it.
	//
	// Written only by the loseOwnAbility mod's Apply, in that effect's
	// timestamp slot; read by catalogAbilityKeyOf (replacement and
	// triggered rows, which drop out of the composite key's definition)
	// and activatedAbilityRows (activated rows). A later layer-6 GRANT
	// of the same text is a different row (GrantedAbilities) and is not
	// touched, which is CR 613.6's "a later effect puts it back". Not
	// copiable (CR 707.2) for the reason GrantedAbilities is not: a copy
	// reads PrintedValues. AbilitiesRemoved dominates: with every own
	// ability gone there is nothing left to name.
	RemovedOwnAbilities []OwnAbilityRemoval

	// GrantedAbilities are the abilities OTHER effects gave this
	// object in layer 6 (CR 113.10, CR 613.1f) — Cryptolith Rite's
	// "{T}: Add one mana of any color" on every creature you control,
	// Chromatic Lantern's on every land. ADR 0093 Decision 1.
	//
	// Each entry names a catalog bundle by key, never a closure: a
	// grant is static catalog data (effects.AbilityGrant), registered
	// under GrantKey, and the reader that wants the abilities asks the
	// catalog for that key exactly as it asks for a card's own. So the
	// last-known-information copy of this struct (the dies harvest)
	// and a snapshot of it both carry nothing but strings and IDs.
	//
	// Written only by GrantAbility, from a layer-6 effect's Apply, in
	// that effect's timestamp slot — the order of this slice IS the
	// layer-6 order. A CR 613.1f removal empties it in its own slot,
	// which is what lets a grant with a LATER timestamp survive the
	// removal (CR 613.6), exactly as a granted keyword does in
	// Abilities above.
	//
	// NOT copiable (CR 707.2): a copy effect reads PrintedValues, never
	// the layered result, so nothing has to remember to leave these
	// out. The copiable grant is Card.GrantedAbilities, a different
	// field on a different struct (#665).
	GrantedAbilities []GrantedAbility

	// BorrowedAbilities are the rows a "has all activated abilities of
	// …" borrow lent this object in layer 6 (ADR 0155 Decision 2): one
	// entry per lent ROW, naming the catalog row it came from. Written
	// only by the borrow step, the last step of the layer-6 bucket, and
	// read only by the activated and mana ability accessors, as their
	// fourth half. NOT composed into CatalogAbilityKey, so a lender's
	// triggers, statics and cost modifiers are never lent. Not copiable
	// (CR 707.2), for GrantedAbilities' reason.
	BorrowedAbilities []BorrowedAbility

	// Controller is the post-layer-2 controller (CR 613.1b). It is
	// the one field here that is NOT a characteristic in the CR 109.3
	// sense — control is a property of the object, not of its
	// printed face — and it lives here anyway because layer 2 is a
	// layer, it has to sort by timestamp against every other layer,
	// and there was nowhere else for its output to land.
	//
	// Seeded from Card.baseController(), overwritten by any layer-2
	// effect that applies, and then MATERIALISED back onto
	// Card.Controller at the end of the recompute. That last step is
	// what makes this field worth having: ~385 sites in the engine
	// and the catalog read Card.Controller, and materialising means
	// all of them are right without being touched. See
	// recomputeLayersLocked.
	Controller uuid.UUID

	// ControlSource names the card whose layer-2 effect last wrote
	// Controller in this pass — the Act of Treason, the Mind Control,
	// the Switcheroo. Zero when no layer-2 effect applied, which is
	// the ordinary case AND the one that matters: a permanent going
	// home because the effect that took it ended has no source, and
	// the EventControlChanged materialiseControlLocked emits says so
	// by leaving Event.Source nil (#930).
	//
	// Written by the layer-2 Apply closures themselves (the engine's
	// setController mod, the catalog's ControlAttachedBySource), so the
	// last write in the bucket's timestamp order is the effect that
	// won CR 613.7 — the same rule that decided Controller, read off
	// the same assignment rather than re-derived.
	ControlSource uuid.UUID

	// ControlEffectController is the controller of the effect that wrote
	// ControlSource: who the "you" of the spell or ability that took
	// control was as it applied (a ScopedEffect's Controller; an Aura's
	// controller). "Whenever a player donates a permanent to another
	// player" (Elusen, the Giving, #6479) asks it: a donation is the
	// loser's own effect. Read with ControlSource, zero with it.
	ControlEffectController uuid.UUID

	// PTDefined records that a layer 7a or 7b effect SET this
	// object's power and toughness in this pass — a
	// characteristic-defining ability (CR 613.4a, Tarmogoyf,
	// Consuming Aberration) or an effect that sets P/T to specific
	// values (CR 613.4b, Humility, Hallowed Haunting over its own
	// Spirit tokens).
	//
	// It is engine bookkeeping rather than a characteristic, and it
	// exists for one reader: the toughness state-based action's
	// stand-in skip (Card.ToughnessIsKnown). The importer writes a 0
	// into Card.Toughness for a printed `*`, and the skip is what
	// stops CR 704.5f from eating every `*` creature whose
	// characteristic-defining ability this engine does not compute.
	// When the engine DOES compute it, the stand-in is not the
	// answer any more and the skip must not cover the object: a
	// Lord of Extinction with every graveyard empty is a real 0/0
	// and dies (#690).
	//
	// Set by applyOneEffectLocked, in the 7a and 7b buckets only,
	// after the effect's Apply has run — so it is true exactly when
	// an effect that defines P/T applied to this object. Layers 7c
	// (modify), 7d (counters) and 7e (switch) do not set it: they
	// move a number that something else has to have defined first.
	//
	// Not compared by sameCharacteristic: the CR 613.8 dependency
	// probe asks what an effect DOES to an object, and "an effect
	// defined the P/T" is a fact about the pass, not about the
	// object. The probe's applyRaw never writes it.
	//
	// Rebuilt from scratch on every recompute with the rest of the
	// Characteristic, so it never goes stale and the snapshot never
	// carries it.
	PTDefined bool

	// Restrictions is the S24 declaration-time restriction set:
	// "can't attack", "can't block", "can't be blocked", "its
	// activated abilities can't be activated". Like Controller it is
	// not a characteristic in the CR 109.3 sense — CR 613 gives
	// restrictions no layer at all, because a restriction is an
	// effect the SOURCE has rather than an ability the restricted
	// permanent has.
	//
	// It lives here anyway because the layer pass is the only thing
	// that knows which permanents a continuous effect applies to.
	// The field is only ever OR'd into and no layer clears it, so
	// the layer a restriction is written in and its timestamp are
	// both irrelevant — and "enchanted creature loses all abilities"
	// cannot strip a Pacifism, which is the rules-correct outcome.
	// restrictions.go has the taxonomy.
	Restrictions Restriction

	// ExtraRestrictions is the second restriction set (CantCrew), for
	// the bits that no longer fit in Restrictions; written and read
	// the same way. restrictions.go.
	ExtraRestrictions ExtraRestriction `json:",omitempty"`

	// ThirdRestrictions is the third restriction set (Angel of
	// Jubilation's world rule), for the bits that no longer fit in
	// ExtraRestrictions; written and read the same way. restrictions.go.
	ThirdRestrictions ThirdRestriction `json:",omitempty"`

	// ManaAbilityLifeTax is the life each mana ability of this
	// permanent costs on top of its own cost: Thran Portal's "Mana
	// abilities of this land cost an additional 1 life to activate"
	// (#5661, CR 118.8). Written by that static's Apply and summed, the
	// way Restrictions is OR'd; read only by manaAbilityRows, which
	// adds it to every row's LifeCost. mana_ability_life_tax.go.
	ManaAbilityLifeTax int

	// AttackRequirements are the CR 508.1d requirements on this
	// object — "attacks each combat if able" (Zurgo Helmsmasher's own,
	// Grand Melee's on every creature, Bident of Thassa's floating one)
	// and "attacks a player other than P if able" (Kardur). #1571,
	// attack_requirements.go.
	//
	// Restrictions' twin, for Restrictions' reasons: not a
	// characteristic in the CR 109.3 sense, written by ordinary static
	// Apply funcs because the layer pass is what knows which
	// permanents an effect reaches, only ever appended to, and never
	// cleared by a layer-6 ability removal — a creature that loses all
	// abilities under Grand Melee still has to attack, because the
	// requirement is Grand Melee's. (A creature's OWN "attacks each
	// combat if able" does go with its abilities: the catalog static
	// that writes it is not applied once CatalogAbilityKey answers
	// empty, CR 613.1f.) One entry per requirement, because CR 508.1d
	// COUNTS them. Goad's pairs are not here: they ride Card.Goads.
	AttackRequirements []AttackRequirement

	// AttackTargetRestrictions are the CR 508.1c restrictions on WHAT
	// this object may attack, keyed on the object itself: "can't attack
	// its owner" (Alexios), "… or planeswalkers its owner controls"
	// (Xantcha, Sleeper Agent). ADR 0106 §2, #1794,
	// attack_target_restrictions.go.
	//
	// AttackRequirements' twin, for the same reasons: written by
	// ordinary layer statics, only ever appended to, never cleared by a
	// layer-6 ability removal (a creature's OWN restriction goes with
	// its abilities because its catalog static stops being applied,
	// CR 613.1f). The owner each one names is read live off the
	// creature, never stored here.
	AttackTargetRestrictions []AttackTargetRestriction `json:",omitempty"`

	// DefenderWaivers are this creature's "can attack … as though it
	// didn't have defender" (CR 702.3b, CR 609.4), each asked per target:
	// Weathered Sentinels' "players who attacked you during their last
	// turn", or Hightide Hermit's every target for a turn. ADR 0106's
	// 2026-10-16 amendment (#1936), defender_waivers.go. The keyword
	// stays: a waiver only answers whether defender stops one attack.
	// Written by ordinary layer-6 statics and the ModWaiveDefender mod,
	// only ever appended to.
	DefenderWaivers []DefenderWaiver `json:",omitempty"`

	// TargetingBars are this permanent's "can't be the target of <spells
	// or abilities with a quality>" statics (#6196, source_targeting_bar.go):
	// Bartel Runeaxe's Aura spells, Raiding Party's white spells and
	// abilities from white sources, Artifact Ward's abilities from
	// artifact sources, Anti-Magic Aura's spells, Lurker's spells until
	// it attacked or blocked. Written by ordinary layer-6 statics — the
	// permanent's own, or an Aura's over the creature it enchants — and
	// only ever appended to. Plain data, so a last-known record carries
	// them.
	TargetingBars []SourceTargetingBar `json:",omitempty"`

	// CantBeAttacked is "this permanent can't be attacked" (The
	// Aetherspark, while it is attached to a creature): the target-keyed
	// twin of AttackTargetRestrictions. Written by an ordinary layer
	// static on the permanent itself; canAttackTargetLocked reads it, so
	// the declaration verbs, the enumerator and the view's attack
	// targets all drop the permanent. Only a planeswalker or battle is
	// ever a target, so it is never read for anything else.
	CantBeAttacked bool `json:",omitempty"`

	// CantBeSacrificed is "this permanent can't be sacrificed" as a
	// static ability (#3275): Alexios, Deimos of Kosmos's own, or one
	// granted to it (Hithlain Rope, Assault Suit). Written by an ordinary
	// layer-6 static, so it goes with the permanent's abilities
	// (CR 613.1f). permanentCantBeSacrificedLocked reads it beside the
	// duration form (ModCantBeSacrificed), so a cost can't be paid with
	// the permanent, an effect can't choose it and the sacrifice route
	// leaves it where it is (CR 101.2).
	CantBeSacrificed bool `json:",omitempty"`

	// BarsControllersEffects is "Spells and abilities you control can't
	// destroy, exile, ... or cause you to sacrifice <this>" (A Good Thing,
	// S82 S9-20, self_effects_bar.go): a resolving spell or ability whose
	// controller is this permanent's controller can't destroy it, exile it
	// or make its controller sacrifice it. Set by a layer-6 static, so a
	// permanent that loses its abilities loses it.
	BarsControllersEffects bool `json:",omitempty"`

	// NoDeathAtZeroToughness is the last clause of "can't die" (Everlasting
	// Lich: "doesn't go to the graveyard for having 0 toughness"): the
	// toughness state-based action, CR 704.5f, does not apply to this
	// creature. Written by an ordinary layer-6 static, so it goes with the
	// permanent's abilities (CR 613.1f). Every other state-based action
	// still applies (lethal damage destroys it unless it is indestructible).
	// The state-based pass reads it where it reads the toughness.
	NoDeathAtZeroToughness bool `json:",omitempty"`

	// CantHaveCounters is "can't have counters put on it" (Blossombind's
	// enchanted creature, #4692, CR 101.2). Written by an ordinary layer-6
	// static of the restricting permanent, so this permanent losing its
	// abilities does not lift it; every counter placement, cost and
	// proliferate choice asks cantHaveCountersLocked (cant_have_counters.go).
	CantHaveCounters bool `json:",omitempty"`

	// CounterCapKind / CounterCap are "this permanent can't have more than
	// N <kind> counters on it" (S82, Rasputin Dreamweaver's seven dream
	// counters). The ability is the permanent's own, written by an ordinary
	// layer-6 static on itself (effects.CounterCap), so a permanent that
	// loses its abilities loses the cap. It does not stop a counter being
	// put on: CR 122.4 / 704.5r remove all but N of that kind as a
	// state-based action (capCountersLocked). CounterCap is meaningful only
	// with a CounterCapKind; an empty kind is no cap.
	CounterCapKind string `json:",omitempty"`
	CounterCap     int    `json:",omitempty"`

	// ColorlessDamageSourceColors is a world rule the permanent carries
	// on itself (#6230): "Black and/or red permanents and spells are
	// colorless sources of damage" (Ghostly Flame) is "BR". A permanent
	// or spell with any of these colours is a colourless source of
	// damage while any permanent on the battlefield has it
	// (damage_source_colorless.go): protection from a colour and every
	// prevention or source filter that reads a damage source's colour see
	// no colour (CR 105.2c). The object's own colours do not change.
	// Colour letters, WUBRG; empty is no rule.
	ColorlessDamageSourceColors string `json:",omitempty"`

	// CantHavePlusOneCounters is "can't have +1/+1 counters put on it"
	// (Blightbeetle's opposing creatures): CantHaveCounters narrowed to the
	// +1/+1 kind. Written by an ordinary layer-6 static of the restricting
	// permanent; the placement doors ask cantHaveCounterKindLocked.
	CantHavePlusOneCounters bool `json:",omitempty"`

	// CantHaveMinusOneCounters is "can't have -1/-1 counters put on it"
	// (the creatures you control beside Melira, Sylvok Outcast or Darksteel
	// Angel): the same prohibition for the -1/-1 kind.
	CantHaveMinusOneCounters bool `json:",omitempty"`

	// CantBeBeamedUp is "can't be beamed up" (Marooned's enchanted
	// permanent): it can't be returned to pay a beam me up cost. Written
	// by an ordinary layer-6 static of the restricting permanent, so this
	// permanent losing its abilities does not lift it; BeamMeUpReturnSpec
	// reads it (beam_me_up.go).
	CantBeBeamedUp bool `json:",omitempty"`

	// FlagbearerTargetRule is "while an opponent is choosing targets as
	// part of casting a spell they control or activating an ability they
	// control, that player must choose at least one Flagbearer on the
	// battlefield if able" (Coalition Flag, Standard Bearer; #6236, CR
	// 601.2c). Written by a layer-6 self static, so it goes with the
	// permanent's abilities, and read by checkFlagbearerTargetsLocked.
	// flagbearer.go.
	FlagbearerTargetRule bool `json:",omitempty"`

	// FlagbearerPlayer is "you are a Flagbearer" (Enroll in the Coalition,
	// S82 gap7 f038, #6479): the controller of the permanent with it is a
	// Flagbearer, so a spell or ability an opponent bound by a
	// FlagbearerTargetRule casts or activates must choose that player as a
	// target if it can (flagbearer.go). Written by a layer-6 self static, so
	// it goes with the permanent's abilities.
	FlagbearerPlayer bool `json:",omitempty"`

	// AnyNumberOfRoles is "any number of Role enchantments can be attached to
	// this permanent" (Maeve, Wearer of Many Hats, S82 gap7 f062, #6479): the CR
	// 704.5z limit of one Role per controller on a permanent does not apply to
	// the host that has it. Written by a layer-6 self static, so it goes with the
	// permanent's abilities, and read by attachmentSBALocked. attach.go.
	AnyNumberOfRoles bool `json:",omitempty"`

	// CantTransform is "this permanent can't transform" (CR 101.2):
	// Immerwolf's "Non-Human Werewolves you control can't transform"
	// (ADR 0132 amendment 2026-10-16, #4071). Written by an ordinary
	// static in layer 6 from the restricting permanent, not by an ability
	// of this one, so this permanent losing its abilities does not lift
	// it. cantTransformLocked reads it, and every in-place turn-over asks
	// it: an instruction to transform or convert (CR 701.28f), and the
	// daybound / nightbound turn-over (cant_transform.go).
	CantTransform bool `json:",omitempty"`

	// AttackBlockPowerFloor, when above zero, is "this creature can't
	// attack or block unless its power is N or greater" (Technodrome,
	// #4678, CR 508.1c, 509.1b). Written by a layer-6 self static, so it
	// goes with the creature's abilities (CR 613.1f), and read by
	// foldPowerFloorLocked once every layer has run (CR 613.11): the
	// condition is the creature's FINISHED power, which no layer-6 effect
	// can see. power_floor.go.
	AttackBlockPowerFloor int `json:",omitempty"`

	// AttackBlockNeedsOtherPower, when above zero, is "this creature
	// can't attack or block unless you control another creature with
	// power N or greater" (Tiger-Dillo, #4459, CR 508.1c, 509.1b).
	// AttackBlockPowerFloor's sibling for a condition on ANOTHER
	// creature's finished power, which no layer-6 effect can see either:
	// a layer-6 self static writes it and foldPowerFloorLocked reads it
	// once every layer has run (CR 613.11). power_floor.go.
	AttackBlockNeedsOtherPower int `json:",omitempty"`

	// AttackBlockPowerCeiling, when above zero, is "creatures with power N
	// or greater can't attack or block" (Hedron Fields of Agadeem, S82
	// gap7 f001, CR 508.1c, 509.1b): AttackBlockPowerFloor's mirror. A
	// layer-6 static writes it onto every creature and foldPowerFloorLocked
	// reads it once every layer has run (CR 613.11), because the condition
	// is the creature's FINISHED power. The lowest ceiling wins.
	AttackBlockPowerCeiling int `json:",omitempty"`

	// PowerGatedGoads are "creatures your opponents control with power
	// less than ~'s power are goaded" (Baeloth Barrityl, Entertainer,
	// #6098): one entry per such static that reaches this creature,
	// written in layer 6 by the static and turned into goad's CR 701.15b
	// requirements by foldPowerGatedGoadsLocked once every layer has run.
	// The comparison is between two FINISHED powers, which no layer-6
	// effect can see, and CR 613.11 applies an effect that says a
	// creature must attack after every other continuous effect, so the
	// fold is the rules' own order. power_gated_goad.go.
	PowerGatedGoads []PowerGatedGoad `json:",omitempty"`

	// CantAttackWithoutAnyOf is "creatures without flying or islandwalk
	// can't attack" (Stormtide Leviathan; Moat's shape): the keyword tokens
	// of which this creature needs at least one to attack. Written by a
	// layer-6 static on the restricting permanent, so the creature losing
	// its own abilities does not lift it, and read by
	// foldAttackNeedsKeywordLocked once every layer has run, because
	// "without flying" is a layer-6 result a timestamp-sorted bucket would
	// read too early (the #1650 reason). attack_needs_keyword.go.
	CantAttackWithoutAnyOf []string `json:",omitempty"`

	// AttackHasteFor are the players "you" of an "all creatures can attack
	// your opponents and planeswalkers your opponents control as though those
	// creatures had haste" static (Frenzied Saddlebrute), one per source. A
	// summoning-sick creature carrying one may be declared attacking any
	// player but that holder, or a planeswalker anyone but that holder
	// controls (CR 302.6, CR 609.4); against the holder it stays sick.
	// attack_haste_waiver.go. Additive pure data, like DefenderWaivers.
	AttackHasteFor []uuid.UUID `json:",omitempty"`

	// BlockRequirements are the CR 509.1c requirements this object
	// carries — "blocks each combat if able" on a would-be blocker
	// (Watchdog, Grand Melee's second line), and on an attacker "all
	// creatures able to block this creature do so" (Lure), "must be
	// blocked if able" (Gaea's Protector) and "must be blocked by
	// exactly one creature if able". #1597, block_requirements.go.
	// #1684 adds "blocks <that attacker> this turn if able" on a
	// would-be blocker (Provoke; BlockRequirement.Attacker) and the
	// filtered Lure (Marble Priest's Walls; BlockRequirement.Filter).
	//
	// AttackRequirements' twin, for the same reasons: written by
	// ordinary layer statics and by ADR 0041 data records, only ever
	// appended to, never cleared by a layer-6 ability removal, one entry
	// per requirement because CR 509.1c counts them.
	BlockRequirements []BlockRequirement

	// CantHave are the keyword tokens this object can't have (CR
	// 101.2, #1651): Arcane Lighthouse's "can't have hexproof or
	// shroud", an Archetype's "can't have or gain trample".
	// Restrictions' twin: written by a layer-6 effect's Apply, only
	// ever appended to, and never cleared by a CR 613.1f ability
	// removal, because the can't-have belongs to the effect's source.
	//
	// It is read once, by enforceCantHaveLocked, straight after the
	// layer-6 bucket, which strips every listed token from Abilities.
	// That is what makes the "can't" beat a grant whatever its
	// timestamp. See cant_have.go.
	CantHave []string `json:",omitempty"`

	// AdditionalBlocks and BlocksAnyNumber are how many attackers this
	// creature can block (CR 509.1a/b, #1706): one, plus
	// AdditionalBlocks ("can block an additional creature each
	// combat" — High Ground, Two-Headed Giant of Foriys; "an
	// additional ninety-nine" — a monstrous Hundred-Handed One), or
	// any number at all when BlocksAnyNumber is set (Palace Guard).
	// BlockCapacity is the one reader.
	//
	// Restrictions' twin in shape: written by ordinary layer statics,
	// only ever added to, never cleared by a layer-6 ability removal.
	// Several "an additional creature" effects add up (High Ground's
	// ruling), and "any number" beats any count. A creature's OWN
	// "can block any number" still goes with its abilities, because
	// the catalog static that writes it is not applied once
	// CatalogAbilityKey answers empty (CR 613.1f); High Ground's does
	// not, because the effect is High Ground's.
	AdditionalBlocks int  `json:",omitempty"`
	BlocksAnyNumber  bool `json:",omitempty"`

	// DamageByToughness is "assigns combat damage equal to its toughness
	// rather than its power" (CR 510.1c, Ghalta the Immovable, Doran the
	// Siege Tower): when it is set and the creature's toughness is
	// greater than its power, combatDamagePower answers with the
	// toughness. A fact about HOW damage is assigned, not a number a
	// layer computes, so it is only ever set, by a static that says so.
	// The combat damage pass reads it through combatDamagePower, once,
	// when it snapshots every combatant's amount.
	DamageByToughness bool `json:",omitempty"`

	// DamageByToughnessAlways is DamageByToughness without the "when
	// greater" clause: "each creature you control assigns combat damage
	// equal to its toughness rather than its power" (Felothar the
	// Steadfast, CR 510.1c). combatDamagePower answers with the
	// toughness even when it is the smaller number.
	DamageByToughnessAlways bool `json:",omitempty"`

	// DamageByManaValue is "assigns combat damage equal to its mana value
	// rather than its power" (Narod, the Beige Flower, S82 gap batch d136,
	// CR 510.1c): combatDamagePower answers with the creature's mana value
	// (CR 202.3, zero for a token or a face-down creature) whatever its power
	// is. A fact about HOW damage is assigned, not a number a layer computes,
	// so it is only ever set, by a layer 6 static that says so. Additive
	// within the schema.
	DamageByManaValue bool `json:",omitempty"`

	// DamageAsPositivePower is "if this creature's power is negative, it
	// assigns combat damage as though its power were positive" (Loot,
	// the Anomaly, #3505): combatDamagePower answers with the absolute
	// value of the creature's unclamped power instead of CR 510.1a's
	// zero. It only matters while the power is negative, and it is a
	// per-creature fact a static sets on itself, so every other creature
	// keeps the clamp. Like DamageByToughness it is how damage is
	// ASSIGNED, not a number a layer computes.
	DamageAsPositivePower bool `json:",omitempty"`

	// AssignsAsThoughUnblocked is "you may have this creature assign its
	// combat damage as though it weren't blocked" (CR 510.1c, Thorn
	// Elemental, Wolverine, Claws Out): a blocked creature that has it is
	// asked, as the combat damage step assigns, whether to divide its
	// damage among its blockers as usual or to assign all of it to the
	// player, planeswalker or battle it is attacking. A fact about HOW
	// damage is assigned, not a number a layer computes, so it is only
	// ever set, by a layer 6 static that says so, and it goes with the
	// creature's abilities. The combat damage pass reads it through
	// Card.assignsAsThoughUnblocked.
	AssignsAsThoughUnblocked bool `json:",omitempty"`

	// MustAssignAsThoughUnblocked is "this creature assigns its combat
	// damage as though it weren't blocked" with no "you may" (CR 510.1c,
	// Outmaneuver): a blocked creature that has it assigns all of its damage
	// to the player, planeswalker or battle it is attacking, with no
	// choice and no lethal damage owed to its blockers. It wins over the
	// optional AssignsAsThoughUnblocked. Set only by a layer 6 scoped
	// effect (ModMustAssignAsThoughUnblocked); the combat damage pass reads
	// it through Card.mustAssignAsThoughUnblocked.
	MustAssignAsThoughUnblocked bool `json:",omitempty"`

	// LethalByPower is "lethal damage dealt to <this creature> is determined
	// by its power rather than its toughness" (Zilortha, Strength Incarnate,
	// IKO): CR 120.6 and 704.5g compare the damage marked on it (and the
	// damage assigned to it, CR 702.19b) with its power, not its toughness.
	// A fact about how lethal damage is judged, not a number a layer
	// computes, so it is only ever set by a layer 6 static that says so.
	// Read through Card.LethalDamageThreshold. Additive within the schema.
	LethalByPower bool `json:",omitempty"`

	// CostPower is how much this creature counts for when it is tapped
	// to pay a crew or saddle cost (ADR 0186 Decision 4, #2705): "this
	// creature saddles Mounts and crews Vehicles as though its power
	// were 2 greater", or "crews Vehicles using its toughness rather
	// than its power". A fact about how the PAYMENT counts the creature,
	// not a number a layer computes: the creature's power is not
	// changed (Dynamite Diver's ruling), so "where X is its power" still
	// reads the real one. Written only by layer 6 statics, only ever
	// appended to like DamageByToughness (a creature's own clause is a
	// selfOnly static on its card or token template, so "loses all
	// abilities" takes it away), and read in one place, Card.CountedPower.
	// Not snapshotted: the effective characteristics are recomputed.
	CostPower []CostPowerRule `json:",omitempty"`

	// PTSwitched records that layer 7d switched Power and Toughness an
	// odd number of times (CR 613.4d, #3996). The pass has already
	// swapped the two fields; the flag is for the counters, which
	// ptWithCounters adds after the pass although CR 613.4c applies them
	// before the switch: it crosses their deltas. Written only through
	// SwitchPowerAndToughness.
	PTSwitched bool `json:",omitempty"`

	// PTLocked records that a ModLockPT record applies (pt_lock.go): the
	// object can't have any power and toughness but PTLockPower and
	// PTLockToughness, whatever else layer 7 and its counters say (CR
	// 101.2). Written only by the record's Apply.
	PTLocked        bool `json:",omitempty"`
	PTLockPower     int  `json:",omitempty"`
	PTLockToughness int  `json:",omitempty"`
}

// SwitchPowerAndToughness is CR 613.4d's switch on a characteristic in
// the middle of the layer pass (sublayer 7d, SubLayer7E_Switch): the power becomes the
// toughness and the toughness the power, and the switch is recorded so
// the P/T counters read after the pass are switched too. Two switches
// undo each other. Every switch effect, a ScopedEffect's ModSwitchPT or a
// static's Apply, goes through this.
func SwitchPowerAndToughness(ch *Characteristic) {
	ch.Power, ch.Toughness = ch.Toughness, ch.Power
	ch.PTSwitched = !ch.PTSwitched
}

// CostPowerUse names the costs a CostPowerRule changes. A bitmask.
type CostPowerUse uint8

const (
	// CostPowerCrew is "crews Vehicles" (CR 702.122a).
	CostPowerCrew CostPowerUse = 1 << iota
	// CostPowerSaddle is "saddles Mounts" (CR 702.171a).
	CostPowerSaddle
	// CostPowerStation is "stations Spacecraft" (CR 702.184a and c; Sulu,
	// Heroic Helmsman): the power a station ability of a Spacecraft reads
	// for the creature tapped to pay it. A Planet's station does not ask
	// for it.
	CostPowerStation
	// CostPowerStationAny is "stations permanents" (CR 702.184c; Tapestry
	// Warden): the power a station ability of ANY permanent, a Planet as
	// well as a Spacecraft, reads for the creature tapped to pay it. A rule
	// that should also reach Spacecraft sets CostPowerStation beside it.
	CostPowerStationAny
)

// CostPowerRule is "this creature [saddles Mounts and] crews Vehicles
// as though its power were N greater" (Bonus N) or "... using its
// toughness rather than its power" (UseToughness). Uses says which
// costs it applies to: a rule for crew alone does not help a creature
// saddle a Mount.
//
// Multiplier is "as though its power were tripled" (3; Sulu, Heroic
// Helmsman). Zero or one leaves the power as it is. It applies before
// any Bonus.
type CostPowerRule struct {
	Uses         CostPowerUse
	Bonus        int
	UseToughness bool
	// UseToughnessIfGreater is "with toughness greater than its power ...
	// using its toughness rather than its power" (Tapestry Warden): the
	// toughness replaces the power only when it is the larger, judged when
	// the cost is paid or resolves, not when the rule is granted.
	UseToughnessIfGreater bool `json:",omitempty"`
	Multiplier            int  `json:",omitempty"`
}

// printedCharacteristic builds a Characteristic from the card's
// immutable printed fields. Called by the layer engine as the
// starting point for every recompute pass — printed values are the
// "layer 0" baseline that layers 1..7 mutate in order.
//
// Type-line parsing is intentionally simple: split on the em-dash
// separator ("Legendary Creature — Human Wizard"), take the left
// half as supertypes + types, the right half as subtypes. Supertypes
// are recognised by name from the small fixed list (legendary,
// basic, snow, world, ongoing). Everything else on the left is a
// type. Empty type lines (placeholder demo cards) yield a
// Characteristic with empty type slices — safe for downstream
// layers to iterate.
//
// Colors come from printedColors: Card.Colors when the importer
// stamped it, the mana cost otherwise. (This comment used to say
// colours were not derived here at all — true at S16 sub-PR 1, wrong
// since S20 stamped Card.Colors, and wrong in a way that mattered:
// the cost-only derivation was what made every colour-indicator face
// read as colourless.)
func (c Card) printedCharacteristic() Characteristic { return printedFresh(&c) }

// printedFresh is printedCharacteristic without the receiver copy: a
// freshly built baseline whose slices the caller owns. The layer
// engine writes its baseline in place, which is why it builds one of
// these rather than reading the cache (printed_cache.go). Every
// read-only caller goes through printedShared instead.
func printedFresh(c *Card) Characteristic {
	// CR 708.2, ADR 0069 decision 3: a face-down permanent IS a 2/2
	// creature with no name, text, subtypes, mana cost or colour.
	// That is not an effect applied to the real card — the object has
	// those characteristics — so it enters at layer 0, the baseline
	// the whole CR 613 pass is applied to. Every later layer and
	// every reader then sees the 2/2 for free.
	if c.faceDownPermanent() {
		return faceDownCharacteristic(*c)
	}
	// The whole face-up baseline is a pure function of printedInputs
	// (printed_cache.go) — that is the property the cache stands on,
	// so the builder lives there and reads nothing else.
	in := printedInputsOf(c)
	ch := in.characteristic()
	// The layer-0 baseline for control (CR 613.1b): who controls
	// this object absent any control-changing continuous effect.
	ch.Controller = c.baseController()
	// S8-23, CR 707.9b: the own rows a copy exception left out are part
	// of the copiable values, so they are missing from the start.
	ch.RemovedOwnAbilities = copyLostAbilities(c.CopyLostAbilities)
	return ch
}

// SetSubtypes is "is a Forest land" / "is an Elk creature" / "isn't a
// creature" — a layer-4 effect that REPLACES the subtype list rather
// than adding to it (CR 205.1b, CR 613.1d).
//
// Every layer-4 subtype replacement in the engine goes through here,
// because replacing the subtypes is also what takes "is every
// creature type" away: a creature that is set to be an Elk is an Elk
// and nothing else, whatever a Maskwood Nexus said earlier in the same
// layer (#670, and the second Maskwood ruling). An ADD —
// `c.Subtypes = append(c.Subtypes, "Swamp")` — deliberately does not
// go through here, because adding a type takes nothing away.
func (c *Characteristic) SetSubtypes(subtypes []string) {
	c.Subtypes = append([]string(nil), subtypes...)
	c.AllCreatureTypes = false
}

// clone returns a deep copy — the slices too, so a caller can mutate
// it without reaching back into the original. The layer engine's
// CR 613.8 dependency probe needs it (layer_dependency.go): a trial
// application must not leave a fingerprint on the real pass.
func (c Characteristic) clone() Characteristic {
	out := c
	out.Types = append([]string(nil), c.Types...)
	out.Subtypes = append([]string(nil), c.Subtypes...)
	out.Supertypes = append([]string(nil), c.Supertypes...)
	out.Colors = append([]string(nil), c.Colors...)
	out.Abilities = append([]string(nil), c.Abilities...)
	out.GrantedAbilities = append([]GrantedAbility(nil), c.GrantedAbilities...)
	out.BorrowedAbilities = append([]BorrowedAbility(nil), c.BorrowedAbilities...)
	out.AttackRequirements = append([]AttackRequirement(nil), c.AttackRequirements...)
	out.PowerGatedGoads = append([]PowerGatedGoad(nil), c.PowerGatedGoads...)
	out.AttackTargetRestrictions = append([]AttackTargetRestriction(nil), c.AttackTargetRestrictions...)
	out.DefenderWaivers = append([]DefenderWaiver(nil), c.DefenderWaivers...)
	out.TargetingBars = append([]SourceTargetingBar(nil), c.TargetingBars...)
	out.BlockRequirements = append([]BlockRequirement(nil), c.BlockRequirements...)
	out.CantHave = append([]string(nil), c.CantHave...)
	out.CostPower = append([]CostPowerRule(nil), c.CostPower...)
	return out
}

// baseController is the controller a permanent reverts to when every
// control-changing effect on it ends — the player who controlled it
// when it entered the battlefield, or its current controller for a
// card the layer engine has not seen enter (anything off the
// battlefield, every test fixture, the demo seed).
//
// Card.BaseController is captured lazily by the recompute and cleared
// on battlefield exit, so it is zero exactly when "the current
// controller IS the base" is true.
func (c *Card) baseController() uuid.UUID {
	if c.BaseController != uuid.Nil {
		return c.BaseController
	}
	return c.Controller
}

// containsKeyword reports whether xs already holds kw. Used to read
// the changeling type fact off the merged printed abilities; the
// battlefield's Layer 6 keyword synth keeps its own copy over in
// cards/effects, where the name would otherwise collide with that
// package's test helpers.
func containsKeyword(xs []string, kw string) bool {
	for _, x := range xs {
		if x == kw {
			return true
		}
	}
	return false
}

// mergePrintedKeywords combines the catalog's own Spec.PrintedKeywords
// with the deck-imported Card.Keywords into the one printed-keyword
// baseline printedCharacteristic starts from. The two sources overlap
// for every catalog card that is also imported from a decklist (see
// the caller's comment), and how they combine depends on whether the
// keyword is CUMULATIVE (KeywordIsCumulative — prowess, toxic,
// CR 702.108b / 702.164b):
//
//   - a keyword that is NOT cumulative is a plain union: present in
//     either source, it appears once in the result, same as before
//     this function existed.
//   - a CUMULATIVE keyword takes the HIGHER of the two sources' own
//     repeat counts, never their sum. A catalog entry that declares
//     one "prowess" and an import that counts two off a doubled
//     oracle line ("Prowess, prowess", #1510) describe the same two
//     abilities, not three — summing would double what the import
//     already counted correctly, and a card that is ONLY imported (no
//     catalog entry) still gets exactly the import's own count.
//
// Catalog keywords are walked first so a card's own PrintedKeywords
// keep first-seen order ahead of the imported ones, matching the
// order the pre-#1510 loop produced for the common case of no
// repeats.
func mergePrintedKeywords(catalog, imported []string) []string {
	if len(catalog) == 0 && len(imported) == 0 {
		return nil
	}
	catalogCounts := countKeywords(catalog)
	importedCounts := countKeywords(imported)

	out := make([]string, 0, len(catalog))
	seen := map[string]bool{}
	add := func(kw string) {
		if seen[kw] {
			return
		}
		seen[kw] = true
		n := 1
		if KeywordIsCumulative(kw) {
			n = catalogCounts[kw]
			if importedCounts[kw] > n {
				n = importedCounts[kw]
			}
			if n < 1 {
				n = 1
			}
		}
		for i := 0; i < n; i++ {
			out = append(out, kw)
		}
	}
	for _, kw := range catalog {
		add(kw)
	}
	for _, kw := range imported {
		add(kw)
	}
	return out
}

// countKeywords tallies how many times each token appears in xs — the
// per-source repeat count mergePrintedKeywords compares to decide a
// cumulative keyword's merged count.
func countKeywords(xs []string) map[string]int {
	if len(xs) == 0 {
		return nil
	}
	counts := make(map[string]int, len(xs))
	for _, x := range xs {
		counts[x]++
	}
	return counts
}

// printedColors is the printed-colour rule for a whole card: the
// STAMPED Colors list when the importer gave us one, falling back to
// the colours in the mana cost.
//
// It used to be the cost alone, which is wrong for three classes of
// card and was a latent bug independent of faces:
//
//   - Devoid (CR 702.114) prints a cost with coloured pips and is
//     colourless anyway. Scryfall's `colors` says so; the cost does
//     not.
//   - CR 105.2c colour indicators — the coloured dot on a card with
//     no mana cost. Every transform back face is in this class:
//     Jace, Telepath Unbound has cost "" and reads as colourless
//     from the cost, blue from the indicator.
//   - Land faces of a modal DFC, which are correctly colourless but
//     used to be indistinguishable from "not stamped".
//
// Empty Colors still means "not stamped" rather than "colourless" —
// tokens and test fixtures never set it — so the cost fallback is
// kept rather than replaced. That matches the posture
// Card.EffectiveColors has taken since S20.
//
// Devoid sits between the two (#2152, CR 702.114a, devoid.go): an
// empty Colors on a card that prints devoid is colourless, not the
// colour of its cost. Scryfall's own empty list for a devoid card was
// indistinguishable from "not stamped", which is how every devoid card
// came to be the colour of its pips.
func printedColors(c Card) []string {
	// CR 903.4b (commander_color.go).
	if cda := c.commanderColorCDA(); cda != "" {
		return []string{cda}
	}
	return printedColorsOf(c.Colors, c.ManaCost, c.printsColorlessCDA())
}

// printedColorsOf is printedColors on the fields it reads, which is
// the shape the printed-characteristic builder (printedInputs) has
// them in. The result is always a fresh slice.
//
// The order is the rule. A stamped colour list is an explicit value
// and is returned as it is (devoid.go says why it beats devoid);
// otherwise devoid (CR 702.114a, a characteristic-defining ability)
// makes the card colourless; otherwise the colours are the cost's.
func printedColorsOf(colors []string, manaCost string, devoid bool) []string {
	if len(colors) > 0 {
		return append([]string(nil), colors...)
	}
	if devoid {
		return nil
	}
	return printedColorsFromCost(manaCost)
}

// printedColorsFromCost extracts the unique WUBRG letters from a
// printed mana-cost string. Drives the printed Colors slice on
// Characteristic, which feeds commander-identity computation
// (S16 sub-PR 5) and any future Layer 5 color-changing effect.
//
// Pure cost-based; doesn't read color-indicator stamps or rules-
// text color words (Bant Charm-style cards). The CR 105.2c "color
// indicator" + CR 903.4 "rules-text color" cases are sandbox
// simplifications — the layer engine's Effective().Colors stays
// the canonical surface so a future card that mutates color works
// through the same path.
func printedColorsFromCost(cost string) []string {
	if cost == "" {
		return nil
	}
	seen := map[byte]bool{}
	out := []string{}
	for i := 0; i < len(cost); i++ {
		b := cost[i]
		if b >= 'a' && b <= 'z' {
			b -= 'a' - 'A'
		}
		if b == 'W' || b == 'U' || b == 'B' || b == 'R' || b == 'G' {
			if !seen[b] {
				seen[b] = true
				out = append(out, string(b))
			}
		}
	}
	return out
}

// Effective returns the card's post-layer-resolution characteristic.
// Sub-PR 3: reads `Card.effective` when populated by the layer
// engine; falls back to printedCharacteristic when nil (card has
// either never been on the battlefield since the most recent
// recompute or is currently in another zone).
//
// Returns by value so callers can't replace the cache. The layer
// engine writes through a different path (recompute owns the
// pointer it allocates per cycle and replaces atomically). The
// SLICES inside the value are shared with that cache, so a caller
// may append to them (they reallocate) but must not write their
// elements.
//
// Off the battlefield the baseline comes from the card's printed-
// characteristic cache (printed_cache.go, #1498), whose slices are
// shared in the same way and under the same rule.
func (c Card) Effective() Characteristic { return effectiveOf(&c) }

// effectiveOf is Effective without the receiver copy — Card is over a
// kilobyte, and the hot readers (the view, the P/T accessors) already
// hold a pointer.
func effectiveOf(c *Card) Characteristic {
	if c.effective != nil {
		return *c.effective
	}
	var ch Characteristic
	if c.zoneLayered != nil {
		// #3862: off the battlefield, the types and colours a static
		// gave this object (zone_layers.go) are its baseline here. The
		// stamp's slices are shared under the same read-only rule. Its
		// baseline already carries the text change (zoneLayerBaseline).
		ch = *c.zoneLayered
	} else {
		ch = printedShared(c)
		// Layer 3 (CR 612.2) for an object no layer pass reaches: a SPELL
		// whose text was changed on the stack reads its changed type line
		// and keywords now, not only once it resolves (ADR 0160, #3872).
		// TextWords is set only on battlefield permanents and stack
		// spells, and a permanent has its pass's characteristic, so this
		// is the spell's case. It never writes through the shared
		// baseline: a changed list comes back as a new slice.
		if c.TextWords != nil && !c.faceDownPermanent() {
			c.TextWords.applyToBaseline(&ch)
		}
	}
	// CR 122.1b / ADR 0101 Decision 4: a keyword counter on a card in
	// another zone gives it that keyword. No layer pass runs there, so
	// the counter's keyword is added straight onto the baseline — the
	// same keywordCounterTokens forEachAbilityToken reads, so the view
	// and HasKeyword cannot disagree. The cached Abilities is clipped
	// to its length, so these appends reallocate rather than write
	// into the cache.
	for _, kw := range keywordCounterTokens(c) {
		ch.Abilities = AppendKeywordAbility(ch.Abilities, kw)
	}
	// #6088, CR 613.1e: and the colour the stack step set on a spell,
	// the same answer EffectiveColors gives.
	if c.stackColored {
		ch.Colors = append([]string(nil), c.stackColors...)
	}
	// S8-32: and the creature types the stack step set on a spell.
	if c.stackSubtyped {
		ch.Subtypes = append([]string(nil), c.stackSubtypes...)
	}
	// ADR 0107 §3: and a keyword the stack step gave a spell, the same
	// list forEachAbilityToken reads, so the stack view shows the
	// rebound a Cast Through Time gives.
	for _, kw := range c.stackGranted {
		ch.Abilities = AppendKeywordAbility(ch.Abilities, kw)
	}
	// ADR 0208, CR 123.6-123.8: and the stickers on a card in a public
	// zone no layer pass reaches.
	applyStickersOffBattlefield(c, &ch)
	// S10-01: the card's own conditional characteristics in every zone
	// (all_zones_self.go), before its perpetual changes, which are later.
	applyAllZonesSelfOffBattlefield(c, &ch)
	// S7-04: and the card's perpetual changes, which no layer pass
	// reaches here either (perpetual.go).
	applyPerpetualOffBattlefield(c, &ch)
	return ch
}

// ParseTypeLine splits a Scryfall-style type line into supertypes,
// types, and subtypes. Examples:
//
//	"Legendary Creature — Human Wizard"
//	  → supertypes: ["Legendary"], types: ["Creature"],
//	    subtypes: ["Human", "Wizard"]
//	"Basic Land — Forest"
//	  → supertypes: ["Basic"], types: ["Land"], subtypes: ["Forest"]
//	"Sorcery"
//	  → supertypes: nil, types: ["Sorcery"], subtypes: nil
//	""
//	  → all nil
//
// The em-dash "—" (U+2014) is the canonical Scryfall separator;
// hyphen-minus "-" is also accepted as a fallback for cards whose
// importer round-tripped through ASCII. Whitespace tokenisation
// handles double-spaces around the dash.
//
// Exported (S16 sub-PR 4) so the protocol layer can do the printed-
// vs-effective comparison in effectiveTypeLine without re-implementing
// the parser.
func ParseTypeLine(typeLine string) (supertypes, types, subtypes []string) {
	if countParseTypeLine {
		parseTypeLineCalls.Add(1)
	}
	return parseTypeLine(typeLine)
}

// parseTypeLine is ParseTypeLine without the test-binary call count —
// for the printed cache's own verification rebuild, which must not
// show up in the count the view's cost test reads.
func parseTypeLine(typeLine string) (supertypes, types, subtypes []string) {
	if typeLine == "" {
		return nil, nil, nil
	}
	left, right := typeLine, ""
	for i := 0; i < len(typeLine); i++ {
		// Look for the em-dash (3-byte UTF-8 sequence E2 80 94) or
		// a plain hyphen surrounded by spaces.
		if i+2 < len(typeLine) && typeLine[i] == 0xE2 && typeLine[i+1] == 0x80 && typeLine[i+2] == 0x94 {
			left = typeLine[:i]
			right = typeLine[i+3:]
			break
		}
	}
	leftTokens := splitWords(left)
	// "Summon [creature type]" is the obsolete creature type line (CR
	// Glossary, "Summon (Obsolete)": such cards read "Creature — [creature
	// type]"). Playtest cards still print it, with or without the dash
	// (Flanking Licid's "Summon Licid", Old Fogey's "Summon — Dinosaur").
	if len(leftTokens) > 0 && leftTokens[0] == "Summon" {
		subtypes = append(append(subtypes, leftTokens[1:]...), splitWords(right)...)
		return nil, []string{"Creature"}, subtypes
	}
	for _, tok := range leftTokens {
		if isSupertype(tok) {
			supertypes = append(supertypes, tok)
		} else {
			types = append(types, tok)
		}
	}
	subtypes = splitWords(right)
	return supertypes, types, subtypes
}

// splitWords tokenises on runs of whitespace. Empty input → nil.
func splitWords(s string) []string {
	var out []string
	start := -1
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '\t' || s[i] == '\n' {
			if start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, s[start:])
	}
	return out
}

// isSupertype reports whether `s` names a CR 205.4 supertype.
// Case-sensitive: Scryfall's type lines normalise capitalisation.
func isSupertype(s string) bool {
	switch s {
	case "Legendary", "Basic", "Snow", "World", "Ongoing", "Token", "Tribal":
		return true
	case HostSupertype:
		// Unstable's "Host" (S7-09, augment.go) sits left of the dash
		// beside the card types; it is not a card type.
		return true
	}
	return false
}
