package game

import (
	"strings"

	"github.com/google/uuid"
)

// carddef.go — the one place the engine reads the card catalog
// (#622, Discussion #561 option A).
//
// The game package cannot import the catalog (the catalog imports
// game), so the boundary is a function variable filled in at boot.
// Until #622 there were twenty-two of them, one per Spec slot, each
// doing its own registry lookup — a 368-byte Spec copied by value —
// and several re-projecting slices on every call: the printed-keyword
// static was synthesised, closure and all, on every layer recompute
// for every keyword card. Now there is one lookup that returns a
// *CardDef built once at effects.Register, with every slot already in
// the shape the engine wants.
//
// The per-slot variables (CatalogTriggers, CatalogStaticAbilities,
// EffectResolver, …) still exist, because two dozen test files stub
// them individually to inject catalog behaviour without importing the
// catalog. They are no longer set by the catalog: init below gives
// each a default that reads its slot off the CardDef, so production
// has one hook and a test can still override one slot. Adding a slot
// is a field on effects.Spec, a field here, one line in
// effects.buildDef, and the call site — plus a per-slot variable only
// if a test needs to stub it.

// CardDef is a catalog card as the engine reads it: every Spec slot,
// precomputed. Built once per card; never mutated after boot, so the
// slices it hands out are shared and read-only.
type CardDef struct {
	// GraveyardManaValue is "Treat this card's mana value as N while it's
	// in your graveyard" (Irrefutable Evidence, S82 S9-20): N, read by
	// manaCostForValue for a card in a graveyard. Zero for every other
	// card.
	GraveyardManaValue int
	// EntryForms are the forms the card's own "as this creature enters, it
	// becomes your choice of ..." clause offers, by the word that chooses
	// each (entry_form.go, CR 208.2b). Nil for every other card.
	EntryForms []EntryForm
	// Resolve runs the card's OnResolve; nil when it has none.
	Resolve func(g *Game, item *StackItem) error
	// ResumeResolve runs the card's OnResolve steps from the position
	// path names (#4019, step_walk.go). Set only when the OnResolve is a
	// step sequence (effects.ResolveSteps); nil leaves the spell's
	// steps unable to park, so they run back to back.
	ResumeResolve func(g *Game, item *StackItem, path []int) error
	// AsEnters runs the card's CR 614.12 "as enters" hook; nil for
	// nearly every card.
	AsEnters func(g *Game, cardID uuid.UUID) error
	// AsEntersOthers runs the card's "as this enters" clause that
	// changes OTHER objects (Ixidron), as part of the entry: after the
	// landing and before any event announces it, with the permanents
	// arriving in the same entry marked (ArrivingForEffect). #3862,
	// as_enters_others.go. Nil for nearly every card.
	AsEntersOthers func(g *Game, cardID uuid.UUID) error
	// AsAnotherEnters runs the card's "As a <kind> enters" clause on
	// ANOTHER permanent's entry (Naming Screen's "As a creature token you
	// control enters, name it", S11-14; as_another_enters.go): sourceID is
	// the permanent with the clause, enteringID the one entering.
	AsAnotherEnters func(g *Game, sourceID, enteringID uuid.UUID) error
	// AsTransformsInto runs the face's "As this permanent transforms
	// into <this face>, …" clause (Sephiroth, One-Winged Angel's Super
	// Nova), registered on the face being turned TO. The transform
	// counterpart of AsEnters: off the stack, run by the in-place verb
	// (TransformPermanentForEffect) whatever effect asked for the
	// transform. Nil for nearly every face. #1574, ADR 0079 amendment
	// 2026-09-24.
	AsTransformsInto func(g *Game, cardID uuid.UUID) error
	// AsAttached runs the permanent's "As this <permanent> becomes
	// attached to a creature, …" clause (Dinosaur Headdress, #2709),
	// off the stack, as AttachForEffect attaches it to a new host. Nil
	// for nearly every card.
	AsAttached func(g *Game, cardID uuid.UUID) error

	StartingLoyalty int
	BattleDefense   int
	// HiddenAgenda is how many card names a conspiracy's hidden agenda
	// secretly chooses as it goes into the command zone: 1 for hidden
	// agenda, 2 for double agenda (CR 702.106a, 702.106f), 0 for every
	// other card. #6102, ADR 0227.
	HiddenAgenda int
	// StartingPlayer marks a face-up conspiracy that makes its owner the
	// starting player (Power Play, #5557): "You are the starting player. If
	// multiple players would be the starting player, one of those players is
	// chosen at random." Read as the deal begins, once the conspiracies are in
	// the command zone; see starting_player_conspiracy.go.
	StartingPlayer bool
	// Pregame is a face-up conspiracy's start-of-game rules (CR 315.5a):
	// a starting hand size, extra opening hands, a number chosen before
	// the deal. Nil for every other card. ADR 0227's 2026-11-30
	// amendment; see conspiracy_pregame.go.
	Pregame *ConspiracyPregame
	// DamageCountsAsYourCommanderDamage is "All damage dealt by this
	// creature to an opponent counts as commander damage for your commander
	// (including noncombat damage and even if this isn't your commander)"
	// (The Good Gamers, S82 seam S10-20): read in the player-damage tail
	// (commander_damage_counts_as.go). False for every other card.
	DamageCountsAsYourCommanderDamage bool
	// Rank is a Rank card's start-of-game rules (S82 seam S7-21,
	// rank.go): a starting life total, "you choose the starting player",
	// tokens its owner starts the game with. Nil for every other card.
	Rank *RankPregame
	// DraftPregameExile is "Before you shuffle your deck to start the
	// game, you may reveal this card from your deck and exile ... you
	// drafted that isn't in your deck" (draft_pregame.go, #6102). Nil for
	// every other card.
	DraftPregameExile *DraftPregameExile
	// StartInOpeningHand is "Before drawing your hand, you may start the
	// game with this in your opening hand. If you do, draw one fewer
	// card." (Rift; S7-06, starting_deck.go). False for every other card.
	StartInOpeningHand bool
	// VanguardRequirement is a vanguard's printed "Requirement —" line
	// as a closed key (ral's Vanguard: only instants, sorceries and
	// lands in the starting deck). A seat whose deck does not meet it
	// is not dealt that vanguard (vanguard_requirement.go). Empty for
	// every other card.
	VanguardRequirement VanguardRequirement
	// BeginInGraveyard is "You may begin the game with this card in your
	// graveyard. If you do, you lose N life." (Buried Ogre;
	// un_one_offs.go, S7-12). Nil for every other card.
	BeginInGraveyard *BeginInGraveyard
	// HasIntensity and StartingIntensity are "Starting intensity N" (an
	// MTG Arena mechanic; S7-14, intensity.go): the card has an
	// intensity, N until something intensifies it. Both zero for every
	// other card.
	HasIntensity      bool
	StartingIntensity int

	// TargetMode is the client hint: the structured clause's Mode
	// when there is one, else the legacy free-form string.
	TargetMode string
	Targets    *TargetSpec

	// ReturnedAura is the enchant clause of the card's Aura form: "enchant
	// Forest you control" on a creature that returns to the battlefield as
	// an Aura (Harold and Bob, First Numens). Not Targets, which a creature
	// spell would read as its own cast-time target. Read through
	// ReturnedAuraSpecFor, and only for a permanent whose Card.ReturnedAura
	// is set. Nil for every card but the ones that return as an Aura.
	ReturnedAura *TargetSpec
	// AttachOnlyTo is an Equipment's static "<this> can be attached only
	// to <a quality>" (Konda's Banner's "a legendary creature", #5846): the
	// one clause the objects it equips must also meet, beyond CR 301.5c's.
	// Read through equipmentAttachOnlyAdmitsLocked, by AttachForEffect and
	// attachmentLegalLocked, so an equip or an effect that would attach it
	// elsewhere does not move it (CR 301.5b, CR 701.3b) and it becomes
	// unattached from a host that stops meeting it (CR 301.5c, CR 704.5n).
	// Not Targets: the equip ability's target is still "target creature
	// you control". Nil for every other card.
	AttachOnlyTo *TargetSpec
	Modes        *ModeSpec

	// Purpose is what the card does, declared on its Spec (ADR 0126
	// §6): the spell's resolution or a permanent's enters effect. Read
	// by the view alone, through CardPurposeOf; the engine never asks.
	// Nil when the card declares none, as three cards in four do: the
	// struct is over 1 KB (#7516).
	Purpose *Purpose

	ManaAbilities []ManaAbilityShape
	Activated     []ActivatedAbilityShape
	// Static includes the Layer 6 keyword static synthesised from
	// PrintedKeywords, appended once at build time.
	Static       []StaticAbility
	Replacements []ReplacementEffect
	// GrantedReplacements are the replacement effects a layer-6 grant
	// bundle carries (Master Chef's "This creature enters with an additional
	// +1/+1 counter on it", Scion of Halaster's draw replacement): a
	// recipient has them while it has the grant, as its own, so the source
	// of each is the recipient and "you" is the recipient's controller.
	// Merged into the composite definition's Replacements
	// (copy_grants.go); empty on every definition but a grant bundle's.
	GrantedReplacements []ReplacementEffect
	// EntersWithCountersFromCast are the card's printed "this
	// permanent enters with N counters on it" clauses whose N is read
	// from the spell that became it (CR 614.1c) — Hangarback Walker's
	// X, Etched Oracle's sunburst. Seeded onto the entry event before
	// the CR 614 pipeline; see entry_counters.go.
	EntersWithCountersFromCast []EntryCountersFromCast
	PrintedKeywords            []string
	Triggered                  []TriggeredAbility
	TriggerDoublers            []TriggerDoubler
	// TriggerSuppressors are the "[an event] doesn't cause abilities to
	// trigger" statics (#1735, trigger_suppression.go).
	TriggerSuppressors []TriggerSuppressor

	// PrintedAbilityRows is the card's own grouping of its rows into its
	// printed non-keyword abilities, one entry per paragraph in printed
	// order (CR 113.2c; printed_abilities.go). Declared only for a card
	// whose grouping PrintedAbilitiesOf cannot derive from its text; nil
	// on every other definition. Data, read by nothing but the grouping.
	PrintedAbilityRows []PrintedAbilityRows

	// ManaTriggers are the CR 605.1b TRIGGERED MANA abilities — the
	// one trigger kind that never uses the stack (CR 605.4a). Kept
	// apart from Triggered because nothing on TriggeredAbility applies
	// to them; see mana_trigger.go and ADR 0074.
	ManaTriggers []ManaTrigger

	AdditionalCost *AdditionalCost
	// OptionalCosts are the additional costs the caster may CHOOSE to
	// pay (ADR 0073) — kicker, multikicker, buyback. The slice order
	// is the index space the announcement and PaidCost.OptionalCosts
	// both name, so it is never re-sorted.
	OptionalCosts    []AdditionalCost
	AlternativeCosts []AlternativeCost
	TapCost          *TapPermanentsCost
	// Delve is CR 702.66: this spell may exile cards from its caster's
	// graveyard to pay generic mana (ADR 0100). Read through DelveFor.
	Delve bool
	// CantSpendMana is "You can't spend mana to cast this spell"
	// (Hogaak, Arisen Necropolis; #6227): the mana half of the total
	// cost must be covered by the convoke taps and the delve exiles
	// alone. Read through CantSpendManaFor into the cast's
	// ManaSpendContext; see cant_spend_mana.go.
	CantSpendMana bool
	// Splice is CR 702.47's "Splice onto [quality] [cost]": while the
	// card is in its owner's hand it may be revealed as they cast a spell
	// of that quality, adding its rules text (the rest of this row) to
	// the spell (#1989, ADR 0202). Read through SpliceAbilityFor.
	Splice *SpliceAbility
	// SpendOnly is the spell's own "Spend only black mana on X" (Drain
	// Life, Consume Spirit) or "Spend only black and/or red mana on X"
	// (Soul Burn), #2556: the colour half of a restriction on the mana
	// that pays THIS spell. The cast pricer stamps it onto the
	// ParsedCost, where costAsPaidByLocked folds it (spend_only.go).
	SpendOnly *ManaSpendOnly
	// SpendOnlySources is the source half — "Spend only mana produced
	// by basic lands to cast this spell" (Imperiosaur) — read into the
	// cast's ManaSpendContext (ManaSpendForCast).
	SpendOnlySources ManaSourceKinds
	// VariableTargetCounts marks a spell whose cost variables after X
	// ({Y}, {Z}) are the target counts of its first clauses, in order
	// (The Ultimate Nightmare; S82 seam S11-08,
	// cost_variables.go). Read through
	// CatalogVariableTargetCounts.
	VariableTargetCounts bool
	// SpellsYouCastHaveDelve is a permanent's "Spells you cast have
	// delve" (Teval, Arbiter of Virtue; ADR 0100 sub-PR 2). Read from
	// the battlefield through DelveForLocked.
	SpellsYouCastHaveDelve bool
	// FirstSpellHasAssist is a permanent's "The first spell you cast during
	// each of your turns has assist" (Yume, Chronicler of Valor). Read from
	// the battlefield through SpellHasAssistLocked.
	FirstSpellHasAssist bool
	// JumpStartSpellsArentExiled is a permanent's "Spells you cast with
	// jump-start aren't exiled" (Jiffy, Vehicle Repairer; S82 seam S8-09).
	// Read from the battlefield as the spell leaves the stack, through
	// altCostExilesFromStackLocked.
	JumpStartSpellsArentExiled bool
	// CastableFromLibraryTop is a card's own "As long as this card is the
	// top card of your library, you may look at it any time and you may
	// cast it" (Chittering Illuminator, Pearl Lake Warden; S82 seam S8-09).
	// Read off the top card of each library (library_top_self.go).
	CastableFromLibraryTop bool

	// AsYouCascadePutALand is "As you cascade, you may put a land card from
	// among the exiled cards onto the battlefield tapped" (Averna, the Chaos
	// Bloom), read live off the battlefield by CascadeForEffect.
	AsYouCascadePutALand bool
	// SplitSecondGrants are a permanent's "<spells> you control have
	// split second" (Samut, Tyrant of Naktamun; #3502). Read live off
	// the battlefield through CatalogSplitSecondGrants; see
	// split_second.go.
	SplitSecondGrants []SplitSecondGrant
	// SplitSecondIfKicked is the spell's own "If this spell was kicked, it has
	// split second" (Molten Disaster, S82 gap c016): stamped on the stack item at
	// the cast, once the kicker choice is known (split_second.go).
	SplitSecondIfKicked bool
	// ActivatesOpponentsArtifacts are a permanent's "You may activate
	// abilities of artifacts your opponents control as though you control
	// them" (The Fearsome Flock, S11-13), read live off the battlefield;
	// see opponents_artifact_activation.go.
	ActivatesOpponentsArtifacts []OpponentsArtifactActivation
	// PlayersCantCommitCrimes is "Players can't commit crimes" (Jace's
	// Thuuuuunder Junction, S82 S11-06): a static of a face-up command-zone
	// source that bars every target choice that would be a crime (CR
	// 700.13) as a spell is cast, an ability is activated or a trigger is
	// put on the stack. Read live by crimesBannedLocked; see crime_ban.go.
	PlayersCantCommitCrimes bool
	// CantAttackWithOddNumber is a face-up conspiracy's "You can't attack
	// with an odd number of creatures" (Rule with an Even Hand, S82 S11-07):
	// its owner's declaration is judged at the CR 508.1 checkpoint and in
	// the CR 508.1d reach. Read by attack_parity.go.
	CantAttackWithOddNumber bool
	// GrantedOptionalCosts are a permanent's "each <kind of> spell you
	// cast has <optional-cost keyword>" (Silverquill, the Disputant's
	// casualty 1; granted_optional_cost.go). Read from the battlefield
	// through OptionalCostsForCastLocked.
	GrantedOptionalCosts []GrantedOptionalCost
	// GrantedTapCosts are a permanent's "<spells> you cast have convoke"
	// (Hoarding Broodlord, Dazzling Theater; granted_tap_cost.go). Read
	// from the battlefield through TapPermanentsCostForCastLocked.
	GrantedTapCosts []GrantedTapCost
	CostModifiers   []CostModifier
	// SelfCostModifiers change what THIS card costs to cast (ADR 0048
	// addendum §11), read by SelfCostModifiersFor for the spell being
	// priced and never from the battlefield.
	SelfCostModifiers []CostModifier

	// SelfAlternativeCosts and SelfOptionalCosts are a GRANT BUNDLE's
	// alternative and optional additional costs for the card that has the
	// bundle perpetually (S8-02, perpetual_self_costs.go): "It perpetually
	// gains 'You may pay {0} rather than pay this spell's mana cost.'"
	// Read only for the card being cast, through CatalogSelfAlternativeCosts
	// and CatalogSelfOptionalCosts under the bundle's own key; never merged
	// into a permanent's statics.
	SelfAlternativeCosts []GrantedAlternativeCost
	SelfOptionalCosts    []AdditionalCost

	// SetInMotionChoosesOpponent is a scheme's "As you set this scheme in
	// motion, choose an opponent." (Bow to My Command, S8-31, #6479):
	// turnSchemeFaceUpLocked asks the archenemy as the scheme turns face
	// up, and the answer lands on the face-up scheme's Card.ChosenPlayer.
	// False for every other card.
	SetInMotionChoosesOpponent bool
	// ExhaustPermissions are the "you may activate exhaust abilities
	// as though they haven't been activated" statics this permanent
	// contributes (#1184) — Elvish Refueler. Read from the
	// battlefield through ExhaustPermissionsForCard.
	ExhaustPermissions []ExhaustPermission
	// BoastLimits are the "creatures you control can boast twice each
	// turn" statics this permanent contributes (CR 702.142, #2697) —
	// Birgi, God of Storytelling. Read from the battlefield through
	// Game.BoastLimitFor.
	BoastLimits []BoastLimit
	// PowerUpExtras are the "each power-up ability of permanents you
	// control can be activated an additional time" statics this
	// permanent contributes (CR 702.193, #4571) — Wonder Man, Hollywood
	// Hero. Read from the battlefield through Game.PowerUpLimitFor.
	PowerUpExtras []PowerUpExtra
	// AttackTaxes are the "creatures can't attack you unless their
	// controller pays {N}" statics this permanent contributes
	// (CR 508.1h, ADR 0080) — Propaganda, Ghostly Prison, Windborn
	// Muse. Read from the battlefield through AttackTaxesForCard.
	AttackTaxes []AttackTax
	// BlockTaxes are the "creatures can't block unless their controller
	// pays {N} for each of those creatures" statics this permanent
	// contributes (CR 509.1d, ADR 0221) — Archangel of Tithes. Read
	// from the battlefield through BlockTaxesForCard.
	BlockTaxes []BlockTax
	// EquipCostAlternatives are the "you may pay {0} rather than pay the
	// equip cost of the first equip ability you activate each turn"
	// clauses this permanent contributes to its controller (CR 118.9,
	// #4475, Kíli the Resourceful). Read from the battlefield through
	// Game.EquipCostAlternativeLocked.
	EquipCostAlternatives []EquipCostAlternative
	// CyclingCostAlternatives are the "you may pay {0} rather than pay
	// cycling costs" clauses this permanent contributes to its controller
	// (CR 118.9, CR 702.29, New Perspectives). Read from the battlefield
	// through Game.CyclingCostAlternativeLocked.
	CyclingCostAlternatives []EquipCostAlternative
	// UnearthCostAlternatives are the "you may pay {0} rather than pay the
	// unearth cost of the first unearth ability you activate each turn"
	// clauses this permanent contributes to its controller (CR 118.9,
	// CR 702.84a, Highway Reaver; S82 GAP11 seam S11-03). Read from the
	// battlefield through Game.UnearthCostAlternativeLocked.
	UnearthCostAlternatives []EquipCostAlternative
	// TargetTaxes are the "spells <whom> cast that target <what> cost an
	// additional N life" statics this permanent contributes (CR 601.2f,
	// #3860) -- Terror of the Peaks. Read from the battlefield through
	// TargetTaxesForCard.
	TargetTaxes []TargetTax
	// CastWhileSearchingLibrary is the card's own "While you're searching
	// your library, you may cast this card from your library." (Panglacial
	// Wurm, CR 608.2g, #6216; search_cast.go).
	CastWhileSearchingLibrary bool
	// SearchAdmitsSelf is the card's own "As you search your library for
	// one or more cards, you may choose this card as one of those cards."
	// (Omnipresent Impostor, S11-14; all_card_names.go).
	SearchAdmitsSelf bool
	// ImposedSacrifices are the "<spells / activated abilities> cost an
	// additional "Sacrifice a <kind>"" statics this permanent contributes
	// (CR 601.2f, 602.2b, #6205) — Drought, Brutal Suppression. Read
	// from the battlefield and folded into each cost's sacrifice clause
	// (imposed_sacrifice.go).
	ImposedSacrifices []ImposedSacrifice
	// LifePerTarget is this card's OWN "This spell costs N life more to
	// cast for each target" (CR 601.2f, #6206) — Phyrexian Purge. Read
	// for the spell being cast, through LifePerTargetFor under
	// CatalogKey, and never from the battlefield: it is the spell's own
	// cost, as SelfCostModifiers are. The zero value is every other card.
	LifePerTarget LifePerTargetCost
	// BlockRules are the CR 509.1b block restrictions with a
	// parameter this permanent imposes while it is on the battlefield
	// — "can't be blocked except by Walls" (Prowler's Helm), "can't
	// be blocked by more than one creature" (Vorrac Battlehorns). Read
	// through CatalogBlockRules, keyed by CatalogAbilityKey; see
	// block_rules.go and ADR 0045's addendum, Decision 11.
	BlockRules []BlockRule
	// AttackLimits are the CR 508.1c count limits this permanent
	// imposes on an attack declaration — "no more than one creature
	// can attack each combat" (Silent Arbiter), "no more than two
	// creatures can attack you each combat" (Crawlspace). Read through
	// CatalogAttackLimits, keyed by CatalogAbilityKey; see
	// attack_limits.go and ADR 0045 Decision 44 (#1507).
	AttackLimits []AttackLimit
	// DealtDamageCantBeRegenerated are this permanent's "creatures dealt
	// damage by this creature this turn can't be regenerated this turn"
	// statics (#1946, CR 701.19c) — Bone Shaman's granted ability. Read
	// from the battlefield through CatalogDealtDamageCantBeRegenerated,
	// keyed by CatalogAbilityKey; see dealt_damage_by.go.
	DealtDamageCantBeRegenerated []DealtDamageCantBeRegenerated
	// SingleSourceLethalOnly is this creature's "can't be destroyed by
	// lethal damage unless lethal damage dealt by a single source is
	// marked on it" static (#6209, CR 704.5g) — Ogre Enforcer. Read
	// through CatalogSingleSourceLethalOnly, keyed by CatalogAbilityKey;
	// see single_source_lethal.go.
	SingleSourceLethalOnly []SingleSourceLethalOnly
	// ExertOnAttack is the static ability "You may exert this creature
	// as it attacks" (CR 701.43d, ADR 0130 §2). Read through
	// CatalogExertOnAttack, keyed by CatalogAbilityKey; see exert.go.
	ExertOnAttack *ExertOnAttack
	// HexproofBypasses are this permanent's "can be the targets of
	// spells and abilities as though they didn't have hexproof"
	// statics (CR 702.11) — Nowhere to Run, Kaya, Bane of the Dead.
	// WardSuppressions are its "ward abilities of those creatures
	// don't trigger" statics (CR 702.21). Both read from the
	// battlefield through CatalogAbilityKey; see hexproof_bypass.go
	// and ADR 0038's amendment of 2026-09-27 (#1560).
	HexproofBypasses []HexproofBypass
	WardSuppressions []WardSuppression
	// TargetingRestrictions are this permanent's "<these> can't be the
	// targets of spells or abilities" statics about a ZONE rather than
	// about itself (ADR 0109 §6, #1885) — Ground Seal's "cards in
	// graveyards", Tomik's "lands on the battlefield and land cards in
	// graveyards … your opponents control". Read from the battlefield
	// through CatalogAbilityKey; see targeting_restriction.go.
	TargetingRestrictions []TargetingRestriction
	CastableZones         []ZoneKind
	// CastableZonesIf are the zones the card opens for itself only
	// while a condition holds (Lightwheel Enhancements, "Max speed —
	// You may cast this card from your graveyard"). Read through
	// cardOpensZoneLocked, beside CastableZones.
	CastableZonesIf []ConditionalCastZone
	// CastsOnlyFromGraveyard is Haakon's "cast this card from your graveyard,
	// but not from anywhere else" (Spec.CastsOnlyFromGraveyard), read by
	// aftermathZoneRule.
	CastsOnlyFromGraveyard bool
	// LandPlayPaysManaCost is "You have to pay [this land's mana cost] to
	// play this land as your land drop" (Glade of the Pump Spells,
	// Spec.LandPlayPaysManaCost), read through CatalogLandPlayPaysManaCost
	// by the land-play branch of CastSpell.
	LandPlayPaysManaCost bool
	// LandCommander is "<this land> can be your commander" on a land (The
	// Magical City, New; S82 GAP9, Q24 a; Spec.LandCommander), read through
	// CatalogLandCommander: as a commander it may be played from the
	// command zone, paying its commander tax (land_commander.go).
	LandCommander bool
	// CantSpendManaToCast is "You can't spend mana to cast this spell"
	// (Hogaak, Arisen Necropolis; Spec.CantSpendManaToCast), read through
	// cantSpendManaToCastLocked: the spell can be cast only when convoke,
	// delve and the other non-mana payments settle its whole cost.
	CantSpendManaToCast bool
	// CantBecomeNight is "It can't become night" (Angel of Eternal Dawn,
	// S82 GAP7 f096, #6479; Spec.CantBecomeNight): while a permanent with it
	// is on the battlefield the game does not become night, however the
	// change is asked for (becomeDayNightLocked). Read through
	// CatalogCantBecomeNight.
	CantBecomeNight bool
	// BedtimeStory is the Saga keyword "Bedtime story" (Night of the Flying
	// Merfolk, Mystery Booster 2 playtest; Spec.BedtimeStory): "Don't put a
	// lore counter on this Saga as it enters. Put a lore counter on it at
	// the beginning of your end step rather than your main phase." Read
	// through the ability key the Saga has now (sagaHasBedtimeStoryLocked),
	// so a Saga that lost its abilities (CR 613.1f) is an ordinary one.
	BedtimeStory bool

	// SpecialActions are the CR 116.2 special actions the card offers
	// from its owner's hand — foretell (CR 702.143a) and suspend
	// (CR 702.62a). Read by PerformSpecialAction and by the
	// legal-move enumerator through SpecialActionsFor. ADR 0062
	// Decision 4.
	SpecialActions []SpecialAction

	// SpecialActionGrants are the special actions this PERMANENT gives
	// to other cards (#1391, Fblthp, Lost on the Range's plot from the
	// top of your library). Read through CatalogSpecialActionGrants;
	// see special_action_grant.go.
	SpecialActionGrants []SpecialActionGrant

	// ChooseOneOrMoreModes is Far Out's static rule for its controller
	// (S10-10, far_out.go): "Rather than choose the indicated number of
	// modes for spells and abilities you control, you may choose one or
	// more modes. You can't choose any mode more than once."
	ChooseOneOrMoreModes bool

	UntapStep             []UntapStepPermission
	UntapStepRestrictions []UntapStepRestriction

	// ForetellOnAnyTurn is "foretelling cards from your hand ... can be done on
	// any player's turn" (Cosmos Charger): while the permanent is on the
	// battlefield its controller may take the foretell special action during
	// any player's turn. Plain data; the timing table reads it.
	ForetellOnAnyTurn bool
	// UntapCounterRemovals are "if this would untap during your untap
	// step, remove a <counter> counter from it instead. If you do, untap
	// it." (#6095, untap_counter_removal.go), read off the permanent's
	// own CatalogAbilityKey, so a grant bundle's are merged in
	// (copy_grants.go) and the recipient has them while it has the grant.
	UntapCounterRemovals []UntapCounterRemoval
	CounterRemovalLocks  []CounterRemovalLock
	UntapCaps            []UntapCap
	UntapOptOuts         []UntapOptOut
	// UntapTypeChoices is Storage Matrix's "each player chooses
	// artifact, creature, or land during their untap step" (#6218,
	// untap_type_choice.go).
	UntapTypeChoices []UntapTypeChoice
	// TurnSkipOffers is Time Vault's "If you would begin your turn
	// while this artifact is tapped, you may skip that turn instead"
	// (#6226, turn_skip_offer.go).
	TurnSkipOffers []TurnSkipOffer

	// DrawStep are the "you draw a card during each opponent's draw
	// step" permissions this source contributes (#1315) —
	// draw_step.go's widening of CR 504.1's turn-based draw, the same
	// shape UntapStep is for CR 502.3's untap. Read from the
	// battlefield AND from every seat's emblem zone through
	// activeDrawStepPermissionsLocked, because CR 114.3 runs an
	// emblem's abilities in the command zone exactly like a
	// permanent's.
	DrawStep []DrawStepPermission

	// CastCondition is the card's own "you may cast this only if …"
	// (CR 205.4e's legendary sorcery, and the "cast only if" family),
	// checked by CastGateLocked at announce and never at resolution.
	// Nil for every card that prints no such clause. ADR 0073 §7.
	CastCondition func(g *Game, controller uuid.UUID, card Card) bool
	// CastConditionLabel is that clause as printed, returned to the
	// client when the gate refuses the cast.
	CastConditionLabel string
	// CastRestrictions are the "can't cast" statics this PERMANENT
	// imposes on other players' casts (Rule of Law, Grafdigger's
	// Cage, Rakdos). Read from the battlefield through
	// CatalogAbilityKey, never from a card's own zone.
	CastRestrictions []CastRestriction
	// LandPlayRestrictions are the "can't play lands" statics this
	// PERMANENT imposes (ADR 0109 §4, #1895). Read from the battlefield
	// through CatalogAbilityKey, like CastRestrictions.
	LandPlayRestrictions []LandPlayRestriction
	// TurnFaceUpRestrictions are the "can't be turned face up" statics
	// this PERMANENT imposes (#5241, turn_face_up_gate.go): Karlov
	// Watchdog. Read from the battlefield through CatalogAbilityKey,
	// like LandPlayRestrictions.
	TurnFaceUpRestrictions []TurnFaceUpRestriction
	// IgnorableEffect says this PERMANENT's static ability may be
	// ignored by the player it bears on, by sacrificing a permanent
	// (CR 116.2d, #1986, ignore_effect.go): Damping Engine. The
	// restrictions that are that ability carry Ignorable. Read from the
	// battlefield through CatalogAbilityKey.
	IgnorableEffect *IgnorableEffect
	// EntryRestrictions are the "can't enter the battlefield" statics
	// this PERMANENT imposes (#1985, entry_gate.go): Worms of the
	// Earth's lands, Grafdigger's Cage's creature cards in graveyards
	// and libraries. Read from the battlefield through
	// CatalogAbilityKey, like LandPlayRestrictions.
	EntryRestrictions []EntryRestriction
	// ActivationRestrictions are the "can't be activated" statics
	// this PERMANENT imposes on other objects' activated abilities
	// (Cursed Totem, Linvala, Collector Ouphe, Pithing Needle). Read
	// from the battlefield through CatalogAbilityKey, never from a
	// card's own zone. #1210, ADR 0073's amendment of 2026-09-22.
	ActivationRestrictions []ActivationRestriction
	// ActivationTimings are the per-player activation-TIMING
	// statements this PERMANENT makes while it is on the battlefield
	// (#1208) — The Wandering Emperor's "you may activate her
	// loyalty abilities any time you could cast an instant", Leonin
	// Shikari's "you may activate equip abilities any time you could
	// cast an instant". Read from the battlefield through
	// CatalogAbilityKey; see activation_timing.go.
	//
	// The activation twin of CastTimings below, and it has only this
	// one home: nothing stores an activation-timing statement,
	// because every card that prints one is a permanent that says it
	// for as long as it is there.
	ActivationTimings []ActivationTiming

	CantBeCountered bool
	// CantBeCopied is "This spell can't be copied" (See Double): the
	// spell's own printed rider, read by every door a spell copy comes
	// through (spell_copy.go). See spellPrintsCantBeCopied.
	CantBeCopied bool
	// FlashWithCleanupSacrifice is "You may cast this spell as though
	// it had flash. If you cast it any time a sorcery couldn't have
	// been cast, the controller of the permanent it becomes sacrifices
	// it at the beginning of the next cleanup step" (#3156). See
	// flash_cleanup_sacrifice.go.
	FlashWithCleanupSacrifice bool
	// FlashIf is "You may cast this spell as though it had flash if
	// <condition>" (#5207): the card's own conditional timing
	// permission. See flash_if.go.
	FlashIf *FlashIf
	// CastTimeValues are the numbers the spell fixes as it is cast
	// (#3781): "where X is the greatest power among creatures you
	// controlled as you cast this spell". See cast_time_values.go.
	CastTimeValues []CastTimeValue
	// ChoosesCreatureTypeAsCast is "<target creatures> of the creature
	// type of your choice" (Selective Snare, #6245): a creature type the
	// caster names as they cast the spell (CR 601.2c, with the targets)
	// on CastSpellParams.ChosenCreatureType. See cast_creature_type.go.
	ChoosesCreatureTypeAsCast bool
	// CantBeCounteredIf is the CONDITIONAL "this spell can't be
	// countered" (Banefire's X of 5 or more, Demonfire's hellbent),
	// judged when something tries to counter the spell. Nil is never.
	CantBeCounteredIf SpellCondition
	// SpellDamageCantBePrevented is the spell's own "the damage can't
	// be prevented" (CR 615.12, ADR 0107 §5), under its condition. Nil
	// is never; see unpreventable_damage.go.
	SpellDamageCantBePrevented SpellCondition
	// SpellsCantBeCountered are this permanent's printed "<these>
	// spells can't be countered" statics (ADR 0106 §4, #1806) —
	// Chimil, the Inner Sun. Read from the battlefield through
	// CounterShieldsForCard, keyed by CatalogAbilityKey; see
	// cant_be_countered.go.
	SpellsCantBeCountered []CounterShieldStatic
	// HandSize are this permanent's printed statics that set or change
	// a player's maximum hand size (ADR 0113 §3, #2074), Spec.NoMaxHandSize
	// folded in. Read from the battlefield through CatalogHandSize, keyed
	// by CatalogAbilityKey; see max_hand_size.go.
	HandSize []HandSizeStatic
	// PoisonTolerance is this permanent's printed "Poison Tolerance +N"
	// (Unknown Event; "It takes N additional poison counters for you to
	// lose the game to poison"). Read from the battlefield through
	// CatalogPoisonTolerance, keyed by CatalogAbilityKey; see
	// poison_tolerance.go.
	PoisonTolerance int
	// SpeedUncapped is this permanent's printed "Your speed can increase
	// beyond 4" (Gomif, Fast Racer). Read from the battlefield through
	// CatalogSpeedUncapped, keyed by CatalogAbilityKey; see speed_uncapped.go.
	SpeedUncapped bool
	// ManaPool are this permanent's printed statics over a pool (Upwelling,
	// Omnath, Kruphix; #2166), read through CatalogManaPool, mana_keep.go.
	ManaPool []ManaPoolStatic
	// PlayerKeywords are the abilities this permanent's printed
	// static gives its CONTROLLER — "You have hexproof" (Leyline of
	// Sanctity, Aegis of the Gods). Engine ability tokens, in the
	// vocabulary protection.go and keywords.go already parse. Read
	// from the battlefield through CatalogAbilityKey, never from a
	// card's own zone; see game.CatalogPlayerKeywords and ADR 0072's
	// 2026-09-22 amendment (#1197).
	PlayerKeywords []string
	// PlayerKeywordsIf are this permanent's printed statics that give
	// its CONTROLLER an ability only while a condition holds — "During
	// your turn, you … have hexproof" (Gruul Spellbreaker). Read beside
	// PlayerKeywords by the same walk; see game.CatalogPlayerKeywordsIf
	// and ADR 0072's 2026-10-16 amendment (#2013).
	PlayerKeywordsIf []PlayerKeywordIf
	// PlayerLifeTotalLocked is this permanent's printed "Your life
	// total can't change" (CR 119.7 / CR 119.8 — Platinum Emperion),
	// about its CONTROLLER. Read from the battlefield through
	// CatalogAbilityKey, never from a card's own zone; see
	// game.CatalogPlayerLifeTotalLocked and ADR 0085 (#1200).
	PlayerLifeTotalLocked bool
	// PlayerLifeFloorOne is this permanent's printed "Damage that would
	// reduce your life total to less than 1 reduces it to 1 instead"
	// (Sustaining Spirit), about its CONTROLLER. Read from the battlefield
	// through CatalogAbilityKey; see game.CatalogPlayerLifeFloorOne and
	// life_floor.go (#5770).
	PlayerLifeFloorOne bool
	// PlayerLifeFloorOneIfCreature is Worship's "If you control a creature,
	// damage that would reduce your life total to less than 1 reduces it to
	// 1 instead": PlayerLifeFloorOne that applies only while its CONTROLLER
	// controls a creature. Read from the battlefield through
	// CatalogAbilityKey; see game.CatalogPlayerLifeFloorOneIfCreature and
	// life_floor.go (S82 GAP batch 119).
	PlayerLifeFloorOneIfCreature bool
	// DamageStaysThroughCleanup is this permanent's printed "Damage
	// isn't removed from this creature during cleanup steps" (CR 514.2 —
	// Ancient Adamantoise). Read from the battlefield through
	// CatalogAbilityKey; see cleanup_damage.go.
	DamageStaysThroughCleanup bool
	// CreaturesKeepDamageThroughCleanup is "Damage isn't removed from
	// creatures during cleanup steps" (Case of the Market Melee) and
	// OpponentsCreaturesKeepDamageThroughCleanup is "...from creatures
	// your opponents control" (Patient Zero): the same CR 514.2
	// exemption as DamageStaysThroughCleanup, over other permanents.
	// Read from the battlefield through CatalogAbilityKey; see
	// cleanup_damage.go (S82 #6479, batch f097).
	CreaturesKeepDamageThroughCleanup          bool
	OpponentsCreaturesKeepDamageThroughCleanup bool
	// LoyaltyTwiceEachTurn is this permanent's printed "You may activate
	// the loyalty abilities of <this> twice each turn rather than only
	// once" (CR 606.3, Urza, Planeswalker). Read from the battlefield
	// through CatalogAbilityKey; see loyalty_limit.go.
	LoyaltyTwiceEachTurn bool
	// YourPlaneswalkersLoyaltyTwiceEachTurn is this permanent's printed
	// "You may activate the loyalty abilities of planeswalkers you
	// control twice each turn rather than only once" (CR 606.3, Oath of
	// Teferi). Read from the battlefield through CatalogAbilityKey; see
	// loyalty_limit.go.
	YourPlaneswalkersLoyaltyTwiceEachTurn bool
	// YourPlaneswalkersLoyaltyTwiceWhileEnteredThisTurn is the same
	// static gated on its source having entered the battlefield this
	// turn: "As long as <this> entered this turn, you may activate the
	// loyalty abilities of planeswalkers you control twice this turn
	// rather than only once" (Quintorius, Fate Splitter, S8-32). Read
	// from the battlefield through CatalogAbilityKey and the turn tally;
	// see loyalty_limit.go.
	YourPlaneswalkersLoyaltyTwiceWhileEnteredThisTurn bool
	// YouAssignAttackersDamage is this permanent's printed "Rather than
	// the attacking player, you assign the combat damage of each creature
	// attacking you. You can divide that creature's combat damage as you
	// choose among any of the creatures blocking it." (Defensive
	// Formation, #6192). Read from the battlefield through
	// CatalogAbilityKey; see defender_assigns.go.
	YouAssignAttackersDamage bool
	// UnblockedAssignsToACreature is this creature's printed "If this
	// creature is unblocked, you may have it assign its combat damage to
	// a creature defending player controls." (Cunning Giant, #6192). Read
	// off the attacker through CatalogAbilityKey; see defender_assigns.go.
	UnblockedAssignsToACreature bool
	// DividesAmongDefender is this creature's printed "You may assign
	// this creature's combat damage divided as you choose among defending
	// player and/or any number of creatures they control." (Butcher
	// Orgg; S82 seam S10-19). Read off the attacker through
	// CatalogAbilityKey; see divide_among_defender.go.
	DividesAmongDefender bool
	// ActivateAsThoughHaste is this permanent's printed "You may
	// activate abilities of creatures you control as though those
	// creatures had haste" (CR 302.6, 609.4; Thousand-Year Elixir).
	// Read from the battlefield through CatalogAbilityKey; see
	// activate_as_though_haste.go.
	ActivateAsThoughHaste bool
	// ActivateAsThoughHasteOthers is the same static over OTHER creatures
	// only: "You may activate abilities of other creatures you control as
	// though those creatures had haste" (Dynaheir, Invoker Adept, #6094).
	// The permanent's own abilities are not reached. Read from the
	// battlefield through CatalogAbilityKey; see
	// activate_as_though_haste.go.
	ActivateAsThoughHasteOthers bool
	// FullTextOfTopGraveyardCreature is this permanent's printed "As
	// long as the top card of your graveyard is a creature card, this
	// creature has the full text of that card" (CR 612.6, Volrath's
	// Shapeshifter, #6233). nil is none. Read from the battlefield by
	// the layer-1 materialiser; see full_text.go.
	FullTextOfTopGraveyardCreature *FullTextStatic
	// EnchantedIsCopyOf is this Aura's printed "Enchanted permanent is a
	// <card>. (It's no longer anything else.)" (Ensoul Ring, S9-10): a
	// static layer-1 copy of a catalog card on the enchanted permanent.
	// nil is none. Read from the battlefield by the layer-1 materialiser;
	// see static_aura_copy.go.
	EnchantedIsCopyOf *EnchantedCopy
	// ExtraVote is this permanent's printed "While voting, you get an
	// additional vote" or "you may vote an additional time" (CR
	// 701.38d, ADR 0146). Read from the battlefield through
	// CatalogExtraVote, keyed by CatalogAbilityKey; see council_vote.go.
	ExtraVote ExtraVote
	// OpponentsFaceVillainousChoicesAgain is this permanent's printed
	// "If an opponent would face a villainous choice, they face that
	// choice an additional time" (CR 701.55c, #3140). Read from the
	// battlefield through CatalogExtraVillainousChoice, keyed by
	// CatalogAbilityKey; see villainous_choice.go.
	OpponentsFaceVillainousChoicesAgain bool
	// ChoosesGuessOutcome is this permanent's printed "If you would
	// guess a card, instead just choose the outcome you want" (The Fact
	// Checker, S82 S11-15, Q32 (a)). Read from the battlefield through
	// CatalogChoosesGuessOutcome, keyed by CatalogAbilityKey; see
	// guess_outcome.go.
	ChoosesGuessOutcome bool
	// CastsTogetherWith is the oracle ID of the card this one is cast
	// together with as one spell, and CastsTogetherTypeLine the type
	// line the two print together (B.F.M., S82 S11-15, Q30 (a)). Read
	// by catalog key through CatalogCastsTogetherWith; see
	// two_card_spell.go.
	CastsTogetherWith     string
	CastsTogetherTypeLine string
	// ControlsOpponentsSearches is this permanent's printed "You
	// control your opponents while they're searching their libraries.
	// While an opponent is searching their library, they exile each
	// card they find. You may play those cards …" (Opposition Agent,
	// CR 723.2, #3998). Read from the battlefield through
	// CatalogControlsOpponentsSearches, keyed by CatalogAbilityKey; see
	// search_control.go.
	ControlsOpponentsSearches bool
	// OpponentsSearchTopN is this permanent's printed "If an opponent
	// would search a library, that player searches the top N cards of
	// that library instead" (Aven Mindcensor, #6090). Zero is none. Read
	// from the battlefield through CatalogOpponentsSearchTopN, keyed by
	// CatalogAbilityKey; see search_top_n.go.
	OpponentsSearchTopN int
	// OpponentsCantSearchLibraries is this permanent's printed "Your
	// opponents can't search libraries" (Stranglehold). Read from the
	// battlefield through CatalogOpponentsCantSearch, keyed by
	// CatalogAbilityKey; see search_cant.go.
	OpponentsCantSearchLibraries bool
	// PlayersCantSearchLibraries is this permanent's printed "Players
	// can't search libraries" (Leonin Arbiter, #6247): every player, its
	// controller included, unless they are ignoring it this turn (CR
	// 116.2d). Read in searchCantLocked through CatalogAbilityKey.
	PlayersCantSearchLibraries bool
	// AttackingPlayerChoosesBlocks is this permanent's printed "The
	// attacking player chooses how each creature blocks each combat"
	// (Invasion Plans). Read from the battlefield through
	// CatalogAttackingPlayerChoosesBlocks, keyed by CatalogAbilityKey; see
	// declaration_control.go.
	AttackingPlayerChoosesBlocks bool
	// OpponentsCantCauseSearch is this permanent's printed "Spells and
	// abilities your opponents control can't cause their controller to
	// search their library" (Ashiok, Dream Render). Read from the
	// battlefield through CatalogOpponentsCantCauseSearch, keyed by
	// CatalogAbilityKey; see search_cant_cause.go.
	OpponentsCantCauseSearch bool
	// DrawsFromBottom is this permanent's printed "You draw cards from
	// the bottom of your library rather than the top" (River Song,
	// #6089). Read from the battlefield through CatalogDrawsFromBottom,
	// keyed by CatalogAbilityKey; see draw_from_bottom.go.
	DrawsFromBottom bool
	// DrawsFromAnywhere is this permanent's printed "You may draw cards
	// from anywhere in your library" (Heart of a Duelist, S82). Read from
	// the battlefield through CatalogDrawsFromAnywhere, keyed by
	// CatalogAbilityKey; see draw_from_anywhere.go.
	DrawsFromAnywhere bool
	// DamageCantBePrevented are this permanent's printed "damage can't
	// be prevented" statics (CR 615.12, ADR 0107 §5). Read from the
	// battlefield through CatalogUnpreventableDamage, keyed by
	// CatalogAbilityKey; see unpreventable_damage.go.
	DamageCantBePrevented []UnpreventableDamageStatic
	// CantGainLife are this permanent's printed "can't gain life"
	// statics (CR 119.7, ADR 0107 §5). Read from the battlefield
	// through CatalogCantGainLife; see cant_gain_life.go.
	CantGainLife []CantGainLifeStatic
	// PlayersCantBecomeMonarch is this permanent's printed "Players can't
	// become the monarch" (Fioran Reformist's democracy, S82 seam S8-13).
	// Read from the battlefield through CatalogPlayersCantBecomeMonarch;
	// see affiliations.go.
	PlayersCantBecomeMonarch bool
	// DrawLimits are this permanent's printed "can't draw more than one
	// card each turn" and "can't draw cards" statics (CR 121.2b, #3927).
	// Read from the battlefield through CatalogDrawLimits; see
	// draw_limit.go.
	DrawLimits []DrawLimitStatic
	// VentureLimits are this permanent's printed "each opponent can't
	// venture into the dungeon more than once each turn" statics (#4100).
	// Read from the battlefield through CatalogVentureLimits; see
	// venture_limit.go.
	VentureLimits []VentureLimitStatic
	// DamageAsThough are this permanent's printed "damage is dealt as
	// though its source had wither / infect" statics (ADR 0108 §10). Read
	// from the battlefield through CatalogDamageAsThough, keyed by
	// CatalogAbilityKey; see damage_as_though.go.
	DamageAsThough []DamageAsThoughStatic
	// AnyColorSpend are this permanent's printed "you may spend mana as
	// though it were mana of any color" statics (CR 609.4b, #1600) —
	// Chromatic Orrery, Mycosynth Lattice, Oath of Nissa. Read from the
	// battlefield through CatalogAnyColorSpend; see spend_any_color.go.
	AnyColorSpend []AnyColorSpendStatic
	// CastAs are this card's printed "you may cast <cards> as though they
	// were <another card>" permissions (S82 GAP8 seam S8-25, cast_as.go):
	// Form of the Mulldrifter, Richard Garfield, Ph.D. Read from the
	// battlefield and the command zone through CatalogCastAs.
	CastAs []CastAsPermission

	// TokenTreatments are "You may treat <A> tokens as though they were
	// <B> tokens and vice versa" statics (S82 GAP12, token_treatment.go):
	// Bin Chicken. Read from the battlefield through
	// CatalogTokenTreatments.
	TokenTreatments []TokenTreatment
	// LifeForMana are this permanent's printed "for each {B} in a cost,
	// you may pay 2 life rather than pay that mana" statics (CR 107.4f,
	// ADR 0131) — K'rrik, Son of Yawgmoth. Read from the battlefield
	// through CatalogLifeForMana; see life_for_mana.go.
	LifeForMana []LifeForManaStatic
	// LegendRuleExemptions are this permanent's printed "the legend rule
	// doesn't apply" statics (CR 704.5j) — Mirror Box, Mirror Gallery,
	// Sakashima of a Thousand Faces. Read from the battlefield through
	// CatalogLegendRuleExemptions; see legend_rule_exemption.go.
	LegendRuleExemptions []LegendRuleExemption
	// ZeroLoyaltyExemptions are this permanent's printed "planeswalkers
	// you control aren't put into their owners' graveyards for having 0
	// loyalty" statics (CR 704.5i, #2797) — Sanctum Lurker. Read from the
	// battlefield through CatalogZeroLoyaltyExemptions; see
	// zero_loyalty_exemption.go.
	ZeroLoyaltyExemptions []ZeroLoyaltyExemption
	// DamageLastLoyalty are this permanent's printed "if damage dealt to
	// a planeswalker you control … would result in all loyalty counters
	// on it being removed, instead all but one of those counters are
	// removed" statics (CR 120.3c, 120.4c, #5646) — Deification. Read
	// from the battlefield through CatalogDamageLastLoyalty; see
	// damage_last_loyalty.go.
	DamageLastLoyalty []DamageLastLoyaltyStatic
	// OpponentEffectProtections are this permanent's printed "spells and
	// abilities your opponents control can't cause you to discard /
	// sacrifice" statics (#2178). Read from the battlefield through
	// CatalogOpponentEffectProtections; see cant_cause_discard_sacrifice.go.
	OpponentEffectProtections []OpponentEffectProtection
	// TriggerTokenProtections are this permanent's printed "triggered
	// abilities you control can't cause you to sacrifice or exile
	// creature tokens you control" statics (#6099). Read from the
	// battlefield through CatalogTriggerTokenProtections; see
	// trigger_token_protection.go.
	TriggerTokenProtections []TriggerTokenProtection
	// GameEndGates are this permanent's printed "you can't lose the
	// game" / "your opponents can't win the game" statics (CR 104.3),
	// scoped relative to its CONTROLLER. Read from the battlefield
	// through CatalogAbilityKey; see game.CatalogGameEndGates and
	// ADR 0057 Decision 4 (#749).
	GameEndGates []GameEndGate
	// GameActionReplacements are this permanent's printed "If you would
	// lose the game / planeswalk, instead …" statics (#6096), read from
	// the battlefield through CatalogGameActionReplacements; see
	// game_action_replacements.go.
	GameActionReplacements []GameActionReplacement
	// CoinFlipRules are this permanent's printed rules over the coins its
	// controller flips (Edgar, King of Figaro's Two-Headed Coin), read from
	// the battlefield through CatalogAbilityKey; see coin_flip_rules.go.
	CoinFlipRules []CoinFlipRule
	// DiceModifiers are this permanent's printed "you may ... to reroll /
	// increase / decrease a die" (Monitor Monitor, Wall of Fortune), read
	// from the battlefield through CatalogAbilityKey in a dice roll's modify
	// window; see dice_modifiers.go.
	DiceModifiers []DiceModifier
	// Emblem is the presentation half of an EMBLEM's catalog entry
	// (CR 114) — its board label and its printed ability text. Set
	// only on an emblem's own def, the one effects.Register files
	// under game.EmblemKey(spec.OracleID), so a non-nil Emblem is how
	// the engine tells an emblem's def from a card's. The emblem's
	// abilities are the ordinary Static and Triggered slots above.
	// See emblem.go and ADR 0064. Added in S40 (#623).
	Emblem *EmblemDef

	// TokenText is the presentation half of a TOKEN TEMPLATE's catalog
	// entry (CR 111.1) — the token's printed ability text, verbatim,
	// as the player reads it on the board. Set only on a token
	// template's own def, the one effects files under
	// game.TokenKey(slug), and only when the token prints something.
	//
	// It is here for the reason EmblemDef.Text is: a token has no
	// printing behind it, so there is no oracle text for the client to
	// fetch and a trigger's Label is a log line, not card text. Read
	// through CatalogTokenText / TokenTextForCard; see token_key.go
	// and ADR 0083.
	TokenText string

	// GrantText is a granted ability BUNDLE's printed text (ADR 0093
	// Decision 8) — the quoted ability as the granting card prints it,
	// "{T}: Add one mana of any color." Set only on a bundle's own def,
	// the one effects files under GrantKey(name), from
	// effects.AbilityGrant.Text.
	//
	// It is here for TokenText's reason: the recipient has no printing
	// that says it has the ability, and a granted trigger has no row on
	// the wire at all, so this string is the only thing that tells a
	// player what their permanent can now do. Read through
	// GrantTextFor.
	GrantText string

	// MergedComponent marks the definition a "merged:" part resolves to
	// (ADR 0223, mutate.go): every ability of a component under a
	// mutated permanent. mergeCatalogParts merges its replacement
	// effects too, which no other granted part carries.
	MergedComponent bool

	// AugmentTrigger is an augment card's incomplete triggered ability
	// (S7-09, augment.go): the trigger condition it prints with no
	// effect ("Whenever you attack with two or more creatures,"). It is
	// not an ability of the card by itself; combined with a host, it
	// completes the host's "When this creature enters, [effect]" row
	// (TriggeredAbility.HostEffect): it is handed a copy of that row and
	// the combined row's label, and returns the row with the augment's
	// condition (its Watches, AppliesTo and any intervening "if") in
	// place of the host's. Nil on every card that is not an augment. A
	// catalog field, never reachable from Game: the combined row is
	// rebuilt from the two definitions by the derived part key.
	AugmentTrigger func(host TriggeredAbility, label string) TriggeredAbility

	// AugmentText is the augment's printed trigger condition, comma and
	// all ("Whenever you attack with two or more creatures,"): the first
	// half of the combined ability's label. Set with AugmentTrigger, or
	// with AugmentActivated (its printed cost and colon, "{5}:").
	AugmentText string

	// AugmentActivated is an augment card whose incomplete ability is an
	// ACTIVATED one (S8-24, augment.go): a cost and a colon with no
	// effect ("{5}:", Steam-Powered). Combined with a host, it completes
	// each of the host's HostEffect rows as an activated ability: this
	// shape's cost (and timing) with the host row's targets, modes and
	// effect. Its own Effect is nil. Nil on every other card; an augment
	// card sets it or AugmentTrigger, never both. A catalog field, never
	// reachable from Game.
	AugmentActivated *ActivatedAbilityShape

	// XMatters says everything the card does scales with the
	// announced X, so X=0 does nothing at all. Read only by the
	// legal-move enumerator, through XMattersFor; see
	// effects.Spec.XMatters and internal/legal/x.go.
	XMatters bool

	// MadnessLife is the "Pay N life" a madness cost adds to its mana
	// (effects.Spec.MadnessLife), read through MadnessLifeFor.
	MadnessLife int
	// LoyaltyCostAdd is "Planeswalkers' loyalty abilities you activate
	// cost an additional [+N] to activate" (Carth the Lion, #6148), read
	// through LoyaltyAdjustedCostForEffect.
	LoyaltyCostAdd int
	// LoyaltyCostAddSubtype narrows LoyaltyCostAdd to planeswalkers with
	// this subtype ("Ral planeswalkers' loyalty abilities", S7-22).
	LoyaltyCostAddSubtype string
	// PromotesCommanderPartner is a commander whose text promotes the
	// other commander to legendary (S7-22), read through
	// CatalogPromotesCommanderPartner as the starting decks are set.
	PromotesCommanderPartner bool
	// CommanderTaxInLife is "Rather than pay {2} for each previous time
	// you've cast this spell from the command zone this game, pay 2 life
	// that many times" (#6151), read through CommanderTaxInLifeFor.
	CommanderTaxInLife bool

	// OpponentCommanderDamageMultiplier is "If an opponent would be dealt
	// commander damage, they receive triple that amount of commander
	// damage instead" (Triple Threat, S8-15): 3. Read through
	// CatalogOpponentCommanderDamageMultiplier off the battlefield
	// permanent. Zero is no such static.
	OpponentCommanderDamageMultiplier int

	// SecretCommanders is Command From the Shadows' "Players play with
	// each of their commanders face down and secret until they cast them
	// for the first time." (S10-03), read through CatalogSecretCommanders
	// off a conspiracy that starts the game face up.
	SecretCommanders bool

	// OldCompanion is "Old Companion — ... (You may cast this from outside
	// the game if this is companion without paying {3} first.)" (The
	// Companion of the Wilds, S10-03): its owner may cast it from their
	// companion container. Read through CatalogOldCompanion.
	OldCompanion bool

	// ChosenPlayerCommanderLimit is "The chosen player's maximum Commander
	// size is one" (Spice Rack, S8-15): 1. The player is the permanent's
	// ChosenPlayer. Read through CatalogChosenPlayerCommanderLimit off the
	// battlefield permanent. Zero is no such static.
	ChosenPlayerCommanderLimit int

	// XCeiling is the spell's printed "X can't be greater than
	// <count>" (#2581), read at announce through XCeilingFor; see
	// x_ceiling.go. Nil for nearly every card.
	XCeiling *XCeiling

	// DefinedX is a spell's X its text defines as one opponent's count
	// (#5458, S82), read at announce through DefinedXFor; see
	// defined_cost_values.go. Nil for nearly every card.
	DefinedX *DefinedX

	// XFloor is the spell's printed "X can't be 0" (Ertai's Meddling, CR
	// 107.3a, 601.2b): the smallest X the caster may announce. Zero is no
	// floor. Read at announce through XFloorFor; see x_floor.go.
	XFloor int

	// WantsDistinctColors marks a spell that READS the colours of the
	// mana that paid for it — converge (CR 207.2c) and sunburst (CR
	// 702.44), and nothing else today. It picks the colour-maximising
	// payment strategy at the cast gate (#761).
	WantsDistinctColors bool
	// ReadsManaSpent is what the card reads of the mana spent to cast a
	// spell or activate an ability (#3855, paper_payment.go): the
	// switch that asks a waived payment what was paid on paper.
	ReadsManaSpent ManaSpentReads

	// WantsManaFrom is the kinds of mana SOURCE this card's text reads
	// back — Treasure, creature, artifact (#1212). Read through
	// CatalogWantsManaFrom; it is an ORDERING HINT for the auto-tapper
	// and never a filter (mana_source.go, autotap.go).
	WantsManaFrom ManaSourceKinds

	// WantsColors is the colours this card's text reads back from its
	// payment — "if {R} was spent to cast it" (#3853). Read through
	// CatalogWantsColors; an ORDERING HINT for the auto-tapper and the
	// pool's spend order, never a filter (autotap_wish.go).
	WantsColors []string
	// WantsColorCount is how many mana of each WantsColors colour the text
	// asks for (#7330): 0 reads as one, 3 is adamant, and
	// WantsEveryColoredMana counts them all. Read through
	// CatalogWantsColorCount, by the auto-tapper's held-cards judge alone.
	WantsColorCount int

	// AdditionalLandPlays is how many EXTRA lands per turn this
	// permanent lets its controller play while it is on the
	// battlefield — 1 for Exploration, 2 for Azusa (#500). Read
	// through CatalogAdditionalLandPlays; see land_drops.go.
	AdditionalLandPlays int

	// ConditionalLandPlays is AdditionalLandPlays that count only while
	// the controller controls ANOTHER permanent of a creature type:
	// Thranduil's Company's "as long as you control another Elf, you may
	// play an additional land on each of your turns". Read through
	// CatalogConditionalLandPlays; see land_drops.go.
	ConditionalLandPlays ConditionalLandPlays

	// CastPermissions are the STANDING cast and play permissions this
	// permanent grants its controller while it is on the battlefield
	// (ADR 0066) — Underworld Breach's escape for every nonland card
	// in your graveyard, Bolas's Citadel's top of the library. Read
	// through CatalogCastPermissions; see cast_permission.go.
	//
	// Derived on every query rather than written onto the player, so
	// two sources compose and one leaving cannot revoke the other's
	// permission. Per-INSTANCE permissions (Snapcaster, impulse exile)
	// are not here — they are granted by an effect and stored on the
	// player.
	CastPermissions []CastPermission

	// GatedCastPermissions are standing permissions gated by an ADR
	// 0071 designation and/or a card Condition (#1314) — Fortune
	// Teller's Talent's level-2 line: "as long as this Class is level
	// 2 or greater [ActiveWhen], you may play cards from the top of
	// your library [if you've cast a spell this turn, Condition]".
	//
	// A separate slice from CastPermissions, not a field on
	// CastPermission itself, because CastPermission is ALSO the type
	// stored on Player.CastPermissions and mirrored into GameSnapshot
	// — see CastPermissionGate's own doc comment. Read through
	// CatalogGatedCastPermissions.
	GatedCastPermissions []CastPermissionGate

	// CastTimings are the per-player cast-timing statements this
	// permanent makes while it is on the battlefield (#1195) —
	// Vedalken Orrery's "you may cast spells as though they had
	// flash", Teferi, Time Raveler's "each opponent can cast spells
	// only any time they could cast a sorcery". Read through
	// CatalogCastTimings; see cast_timing.go.
	//
	// Derived on every query rather than written onto a player, for
	// the reason CastPermissions gives one field up. A statement that
	// OUTLIVES its source (Emergence Zone's "this turn") is not here:
	// it is granted by an effect and stored on the player.
	CastTimings []CastTimingRule

	// GrantedAlternativeCosts are the alternative costs (CR 118.9) this
	// permanent offers its controller for each spell they cast while it
	// is on the battlefield (ADR 0118 §3, #2163) — Jodah, Archmage
	// Eternal's {W}{U}{B}{R}{G}, Omniscience's free cast from hand. Read
	// through CatalogGrantedAlternativeCosts; see
	// granted_alternative_cost.go. Derived on every query, for the
	// reason CastPermissions gives.
	GrantedAlternativeCosts []GrantedAlternativeCost

	// OpeningHand is the CR 103.6 action this card offers from its
	// owner's opening hand (ADR 0133) — "you may begin the game with
	// this on the battlefield" on a Leyline, with Gemstone Caverns'
	// riders. Read through CatalogOpeningHand when the mulligan window
	// closes; see opening_hand.go. Nil for every other card.
	OpeningHand *OpeningHandAction

	// ChoosesCommanderColor is CR 903.4b's "If <this> is your
	// commander, choose a color before the game begins. <This> is the
	// chosen color." Read through CatalogChoosesCommanderColor; see
	// commander_color.go.
	ChoosesCommanderColor bool

	// MulliganExileHand is Serum Powder's "Any time you could mulligan
	// and this card is in your hand, you may exile all the cards from
	// your hand, then draw that many cards." Read through
	// CatalogMulliganExileHand while the mulligan window is open; see
	// mulligan_exile_hand.go (#6126).
	MulliganExileHand bool

	// MulliganRevealLookTop is No-Regrets Egret's "Any time you could
	// mulligan and this card is in your hand, you may reveal it. If you
	// do, look at the top N cards of your library." N, or 0 for every
	// other card; see mulligan_look_top.go (S9-13, #6479).
	MulliganRevealLookTop int

	// ReverseMiracleCost is Sunimret's "Reverse miracle {B} (If this card
	// is on the bottom of your library as you begin searching it, you may
	// cast it by paying its reverse miracle cost.)": the cost, or "" for
	// every other card. Read through catalogDef while a library search is
	// open; see reverse_miracle.go (S9-13, #6479).
	ReverseMiracleCost string

	// ScrycastCost is Biting Remark's "Scrycast {0} (If you see this card
	// while scrying, you may reveal it and cast it by paying {0}.)": the
	// cost, or "" for every other card. Read through catalogDef while a
	// scry prompt is open; see scry_cast.go (S9-13, #6479).
	ScrycastCost string

	// LibraryTopVisible is how far this permanent makes its
	// controller's top library card visible (CR 401.5) — "you may look
	// at the top card of your library any time" is LibraryTopOwner,
	// "play with the top card of your library revealed" is
	// LibraryTopRevealed, and "players play with the top card of their
	// libraries revealed" (Field of Dreams, #1997) is
	// LibraryTopRevealedEachPlayer, which reaches every library. Read
	// through CatalogLibraryTopVisible; see library_top.go.
	LibraryTopVisible LibraryTopVisibility

	// LibraryTopVisibleWhen gates LibraryTopVisible by a designation:
	// "Solved — You may look at the top card of your library any time"
	// (Case of the Locked Hothouse). The zero Designation is no gate. The
	// clause counts only while the permanent's own designation is active
	// (LibraryTopVisibilityLocked). Read through
	// CatalogLibraryTopVisibleWhen.
	LibraryTopVisibleWhen Designation

	// LibraryTopVisibleIf gates LibraryTopVisible by the top card itself:
	// "As long as the top card of your library is a Faerie or instant
	// card, you may look at it any time" (Oura, the Imitator, S82 GAP7
	// f095, #6479). The clause counts only while the controller's top
	// library card passes it (LibraryTopVisibilityLocked); a library with
	// no card has no top card and shows nothing. Nil is no gate. Catalog
	// data, never state. Read through CatalogLibraryTopVisibleIf.
	LibraryTopVisibleIf func(top Card) bool

	// HandsRevealed is whose hands this permanent's static reveals:
	// "your opponents play with their hands revealed" (Telepathy) is
	// HandRevealOpponents, "players play with their hands revealed"
	// (Revelation) HandRevealEachPlayer. Read through
	// CatalogHandsRevealed; see hand_revealed.go (ADR 0199).
	HandsRevealed HandRevealScope

	// RevealsChosenPlayersDraws is "The chosen player reveals each card
	// they draw" (Booby Trap, #6238): every card the permanent's
	// ChosenPlayer draws is revealed to every player as it is drawn (CR
	// 701.20a), while the permanent is on the battlefield with its
	// abilities. Read in the draw path (draw_reveal.go).
	RevealsChosenPlayersDraws bool

	// RevealsEveryPlayersDraws is "Players reveal each card they draw"
	// (Sea of Sand, S8-32): every card any player draws is revealed as
	// it is drawn (CR 701.20a), from a permanent with its abilities or a
	// face-up plane (CR 901.7). Read in the draw path (draw_reveal.go).
	RevealsEveryPlayersDraws bool

	// AttackOnlyNearestOpponentInChosenDirection is "each player may
	// attack only the nearest opponent in the chosen direction and
	// planeswalkers controlled by that opponent" (Pramikon, Sky
	// Rampart), with the direction read off the permanent's "choose
	// left or right" answer (Card.ChosenOption). Read by
	// attackDirectionRulesLocked; see attack_direction.go (ADR 0206).
	AttackOnlyNearestOpponentInChosenDirection bool

	// LooksAtFaceDownCreatures is "you may look at face-down creatures
	// your opponents control any time" (Found Footage, #5251): this
	// permanent's controller may look at every face-down creature they
	// don't control while it is on the battlefield. Read by
	// faceDownLookHoldersLocked through catalogAbilityKeyOf and never
	// written into KnownBy; see face_down_look.go.
	LooksAtFaceDownCreatures bool

	// InvertsUntilEndOfTurnPumps is "If a creature would get + some amount
	// of power or toughness until end of turn, instead it gets - that
	// amount of power or toughness" (Surprise, Nerd!, S9-21): read as an
	// until-end-of-turn layer-7c record is registered (inverted_pumps.go),
	// from a permanent with its abilities.
	InvertsUntilEndOfTurnPumps bool

	// PowerPerShorterCreature is "~ gets +N/+0 for each creature on the
	// battlefield that it's taller than. (A creature's height is equal to
	// its toughness plus its mana value.)" (The Judge of Height, S9-21):
	// N, read once every other layer-7 effect has applied
	// (height_power.go). Zero for every other card.
	PowerPerShorterCreature int

	// OpponentsCantRemovePoisonCounters is "Your opponent can't ... remove
	// poison counters" (Quest Compleated Beast, S9-21): no effect removes a
	// poison counter from an opponent of the permanent's controller while
	// it is on the battlefield with its abilities (poison_removal_gate.go).
	OpponentsCantRemovePoisonCounters bool

	// DiscardByOpponent and DiscardByOpponentForHand are what the card
	// declares about "if a spell or ability an opponent controls causes
	// you to discard" (ADR 0153 §5): its own shape while it sits in a
	// hand, and the shape it gives every card in its controller's hand
	// while it is on the battlefield (Nephalia Academy). Read through
	// CatalogDiscardByOpponent; see discard_by_opponent.go.
	DiscardByOpponent        DiscardByOpponentKind
	DiscardByOpponentForHand DiscardByOpponentKind

	// PrintedColorless is a printed "<this> is colorless." (Ghostfire): a
	// characteristic-defining ability (CR 604.3) read where devoid is, in
	// the colour baseline (devoid.go printsColorlessCDA, printed_cache.go).
	// False for every other card.
	PrintedColorless bool

	// TeachCost is a printed "Teach {cost}" (Pyromancy 101, a Mystery
	// Booster 2 playtest Lesson; teach.go): as the spell resolves it is
	// exiled taught to a creature its controller controls, which then has
	// "{T}: Copy the exiled card. You may cast the copy for its teach
	// cost." Empty for every other card.
	TeachCost string
}

// CatalogLookup is the one production hook: the catalog's definition
// for a CatalogKey, or nil when the card has no entry. Set by the
// effects package at boot; nil means no catalog is wired and every
// card is a manual sandbox card.
var CatalogLookup func(key string) *CardDef

// catalogDef is CatalogLookup with the nil-hook and empty-key guards
// every caller wants.
func catalogDef(key string) *CardDef {
	if CatalogLookup == nil || key == "" {
		return nil
	}
	// CR 707.9a, #665: a key carrying granted-ability names is
	// answered with the card's definition merged with each grant's.
	// This is the ONE place a granted ability becomes findable, which
	// is why every existing reader — the trigger harvest, the layer
	// pass, the activation path, the view — needed no change of its
	// own. See copy_grants.go.
	//
	// Since ADR 0093 the same composite carries LAYER-6 grants too
	// (CatalogAbilityKey), and its base may be empty ("|grant:<a>").
	if strings.IndexByte(key, grantKeySeparator[0]) >= 0 {
		return mergedCatalogDef(key)
	}
	// ADR 0103: a fused split spell's key is synthetic, answered from
	// its two halves' own entries (split_fuse.go).
	if strings.HasSuffix(key, fusedKeySuffix) {
		return fusedCatalogDef(strings.TrimSuffix(key, fusedKeySuffix))
	}
	return CatalogLookup(key)
}

func init() {
	EffectResolver = func(g *Game, item *StackItem, key string) error {
		if d := catalogDef(key); d != nil && d.Resolve != nil {
			return d.Resolve(g, item)
		}
		return nil
	}
	ETBEffectHook = func(g *Game, cardID uuid.UUID, key string) error {
		if d := catalogDef(key); d != nil && d.AsEnters != nil {
			return d.AsEnters(g, cardID)
		}
		return nil
	}
	IsCatalogCard = func(key string) bool { return catalogDef(key) != nil }
	CatalogStartingLoyalty = func(key string) int {
		if d := catalogDef(key); d != nil {
			return d.StartingLoyalty
		}
		return 0
	}
	CatalogBattleDefense = func(key string) int {
		if d := catalogDef(key); d != nil {
			return d.BattleDefense
		}
		return 0
	}
	CatalogTargetMode = func(key string) string {
		if d := catalogDef(key); d != nil {
			return d.TargetMode
		}
		return ""
	}
	CatalogTargetSpec = func(key string) *TargetSpec {
		if d := catalogDef(key); d != nil {
			return d.Targets
		}
		return nil
	}
	CatalogModeSpec = func(key string) *ModeSpec {
		if d := catalogDef(key); d != nil {
			return d.Modes
		}
		return nil
	}
	CatalogManaAbilities = func(key string) []ManaAbilityShape {
		if d := catalogDef(key); d != nil {
			return d.ManaAbilities
		}
		return nil
	}
	CatalogActivatedAbilities = func(key string) []ActivatedAbilityShape {
		if d := catalogDef(key); d != nil {
			return d.Activated
		}
		return nil
	}
	CatalogStaticAbilities = func(key string) []StaticAbility {
		if d := catalogDef(key); d != nil {
			return d.Static
		}
		return nil
	}
	CatalogReplacements = func(key string) []ReplacementEffect {
		if d := catalogDef(key); d != nil {
			return d.Replacements
		}
		return nil
	}
	CatalogEntersWithCountersFromCast = func(key string) []EntryCountersFromCast {
		if d := catalogDef(key); d != nil {
			return d.EntersWithCountersFromCast
		}
		return nil
	}
	CatalogPrintedKeywords = func(key string) []string {
		if d := catalogDef(key); d != nil {
			return d.PrintedKeywords
		}
		return nil
	}
	CatalogTriggers = func(key string) []TriggeredAbility {
		if d := catalogDef(key); d != nil {
			return d.Triggered
		}
		return nil
	}
	CatalogManaTriggers = func(key string) []ManaTrigger {
		if d := catalogDef(key); d != nil {
			return d.ManaTriggers
		}
		return nil
	}
	CatalogTriggerDoublers = func(key string) []TriggerDoubler {
		if d := catalogDef(key); d != nil {
			return d.TriggerDoublers
		}
		return nil
	}
	CatalogTriggerSuppressors = func(key string) []TriggerSuppressor {
		if d := catalogDef(key); d != nil {
			return d.TriggerSuppressors
		}
		return nil
	}
	CatalogAdditionalCost = func(key string) *AdditionalCost {
		if d := catalogDef(key); d != nil {
			return d.AdditionalCost
		}
		return nil
	}
	CatalogOptionalCosts = func(key string) []AdditionalCost {
		if d := catalogDef(key); d != nil {
			return d.OptionalCosts
		}
		return nil
	}
	CatalogAlternativeCosts = func(key string) []AlternativeCost {
		if d := catalogDef(key); d != nil {
			return d.AlternativeCosts
		}
		return nil
	}
	CatalogTapPermanentsCost = func(key string) *TapPermanentsCost {
		if d := catalogDef(key); d != nil {
			return d.TapCost
		}
		return nil
	}
	CatalogSpellSpendOnly = func(key string) *ManaSpendOnly {
		if d := catalogDef(key); d != nil {
			return d.SpendOnly
		}
		return nil
	}
	CatalogSpellSpendOnlySources = func(key string) ManaSourceKinds {
		if d := catalogDef(key); d != nil {
			return d.SpendOnlySources
		}
		return 0
	}
	CatalogVariableTargetCounts = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.VariableTargetCounts
		}
		return false
	}
	CatalogDelve = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.Delve
		}
		return false
	}
	CatalogCantSpendMana = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.CantSpendMana
		}
		return false
	}
	CatalogGrantedTapCosts = func(key string) []GrantedTapCost {
		if d := catalogDef(key); d != nil {
			return d.GrantedTapCosts
		}
		return nil
	}
	CatalogGrantedOptionalCosts = func(key string) []GrantedOptionalCost {
		if d := catalogDef(key); d != nil {
			return d.GrantedOptionalCosts
		}
		return nil
	}
	CatalogAsYouCascadePutsALand = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.AsYouCascadePutALand
		}
		return false
	}
	CatalogSpellsHaveDelve = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.SpellsYouCastHaveDelve
		}
		return false
	}
	CatalogCastableFromLibraryTop = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.CastableFromLibraryTop
		}
		return false
	}
	CatalogJumpStartSpellsArentExiled = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.JumpStartSpellsArentExiled
		}
		return false
	}
	CatalogFirstSpellHasAssist = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.FirstSpellHasAssist
		}
		return false
	}
	CatalogCostModifiers = func(key string) []CostModifier {
		if d := catalogDef(key); d != nil {
			return d.CostModifiers
		}
		return nil
	}
	CatalogExhaustPermissions = func(key string) []ExhaustPermission {
		if d := catalogDef(key); d != nil {
			return d.ExhaustPermissions
		}
		return nil
	}
	CatalogBoastLimits = func(key string) []BoastLimit {
		if d := catalogDef(key); d != nil {
			return d.BoastLimits
		}
		return nil
	}
	CatalogPowerUpExtras = func(key string) []PowerUpExtra {
		if d := catalogDef(key); d != nil {
			return d.PowerUpExtras
		}
		return nil
	}
	CatalogActivationRestrictions = func(key string) []ActivationRestriction {
		if d := catalogDef(key); d != nil {
			return d.ActivationRestrictions
		}
		return nil
	}
	CatalogActivationTimings = func(key string) []ActivationTiming {
		if d := catalogDef(key); d != nil {
			return d.ActivationTimings
		}
		return nil
	}
	CatalogAttackTaxes = func(key string) []AttackTax {
		if d := catalogDef(key); d != nil {
			return d.AttackTaxes
		}
		return nil
	}
	CatalogBlockTaxes = func(key string) []BlockTax {
		if d := catalogDef(key); d != nil {
			return d.BlockTaxes
		}
		return nil
	}
	CatalogEquipCostAlternatives = func(key string) []EquipCostAlternative {
		if d := catalogDef(key); d != nil {
			return d.EquipCostAlternatives
		}
		return nil
	}
	CatalogCyclingCostAlternatives = func(key string) []EquipCostAlternative {
		if d := catalogDef(key); d != nil {
			return d.CyclingCostAlternatives
		}
		return nil
	}
	CatalogUnearthCostAlternatives = func(key string) []EquipCostAlternative {
		if d := catalogDef(key); d != nil {
			return d.UnearthCostAlternatives
		}
		return nil
	}
	CatalogCastWhileSearchingLibrary = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.CastWhileSearchingLibrary
	}
	CatalogSearchAdmitsSelf = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.SearchAdmitsSelf
	}
	CatalogTargetTaxes = func(key string) []TargetTax {
		if d := catalogDef(key); d != nil {
			return d.TargetTaxes
		}
		return nil
	}
	CatalogImposedSacrifices = func(key string) []ImposedSacrifice {
		if d := catalogDef(key); d != nil {
			return d.ImposedSacrifices
		}
		return nil
	}
	CatalogBlockRules = func(key string) []BlockRule {
		if d := catalogDef(key); d != nil {
			return d.BlockRules
		}
		return nil
	}
	CatalogAttackLimits = func(key string) []AttackLimit {
		if d := catalogDef(key); d != nil {
			return d.AttackLimits
		}
		return nil
	}
	CatalogDealtDamageCantBeRegenerated = func(key string) []DealtDamageCantBeRegenerated {
		if d := catalogDef(key); d != nil {
			return d.DealtDamageCantBeRegenerated
		}
		return nil
	}
	CatalogSingleSourceLethalOnly = func(key string) []SingleSourceLethalOnly {
		if d := catalogDef(key); d != nil {
			return d.SingleSourceLethalOnly
		}
		return nil
	}
	CatalogExertOnAttack = func(key string) *ExertOnAttack {
		if d := catalogDef(key); d != nil {
			return d.ExertOnAttack
		}
		return nil
	}
	CatalogHexproofBypasses = func(key string) []HexproofBypass {
		if d := catalogDef(key); d != nil {
			return d.HexproofBypasses
		}
		return nil
	}
	CatalogWardSuppressions = func(key string) []WardSuppression {
		if d := catalogDef(key); d != nil {
			return d.WardSuppressions
		}
		return nil
	}
	CatalogCastableZones = func(key string) []ZoneKind {
		if d := catalogDef(key); d != nil {
			return d.CastableZones
		}
		return nil
	}
	CatalogCastsOnlyFromGraveyard = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.CastsOnlyFromGraveyard
		}
		return false
	}
	CatalogCantBecomeNight = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.CantBecomeNight
		}
		return false
	}
	CatalogLandPlayPaysManaCost = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.LandPlayPaysManaCost
		}
		return false
	}
	CatalogLandCommander = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.LandCommander
		}
		return false
	}
	CatalogCantSpendManaToCast = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.CantSpendManaToCast
		}
		return false
	}
	CatalogCastableZonesIf = func(key string) []ConditionalCastZone {
		if d := catalogDef(key); d != nil {
			return d.CastableZonesIf
		}
		return nil
	}
	CatalogSpecialActions = func(key string) []SpecialAction {
		if d := catalogDef(key); d != nil {
			return d.SpecialActions
		}
		return nil
	}
	CatalogSpecialActionGrants = func(key string) []SpecialActionGrant {
		if d := catalogDef(key); d != nil {
			return d.SpecialActionGrants
		}
		return nil
	}
	CatalogCastRestrictions = func(key string) []CastRestriction {
		if d := catalogDef(key); d != nil {
			return d.CastRestrictions
		}
		return nil
	}
	CatalogLandPlayRestrictions = func(key string) []LandPlayRestriction {
		if d := catalogDef(key); d != nil {
			return d.LandPlayRestrictions
		}
		return nil
	}
	CatalogTurnFaceUpRestrictions = func(key string) []TurnFaceUpRestriction {
		if d := catalogDef(key); d != nil {
			return d.TurnFaceUpRestrictions
		}
		return nil
	}
	CatalogIgnorableEffect = func(key string) *IgnorableEffect {
		if d := catalogDef(key); d != nil {
			return d.IgnorableEffect
		}
		return nil
	}
	CatalogEntryRestrictions = func(key string) []EntryRestriction {
		if d := catalogDef(key); d != nil {
			return d.EntryRestrictions
		}
		return nil
	}
	CatalogTargetingRestrictions = func(key string) []TargetingRestriction {
		if d := catalogDef(key); d != nil {
			return d.TargetingRestrictions
		}
		return nil
	}
	CatalogUntapStepPermissions = func(key string) []UntapStepPermission {
		if d := catalogDef(key); d != nil {
			return d.UntapStep
		}
		return nil
	}
	CatalogDrawStepPermissions = func(key string) []DrawStepPermission {
		if d := catalogDef(key); d != nil {
			return d.DrawStep
		}
		return nil
	}
	CatalogForetellOnAnyTurn = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.ForetellOnAnyTurn
		}
		return false
	}
	CatalogUntapStepRestrictions = func(key string) []UntapStepRestriction {
		if d := catalogDef(key); d != nil {
			return d.UntapStepRestrictions
		}
		return nil
	}
	CatalogCounterRemovalLocks = func(key string) []CounterRemovalLock {
		if d := catalogDef(key); d != nil {
			return d.CounterRemovalLocks
		}
		return nil
	}
	CatalogUntapCaps = func(key string) []UntapCap {
		if d := catalogDef(key); d != nil {
			return d.UntapCaps
		}
		return nil
	}
	CatalogUntapOptOuts = func(key string) []UntapOptOut {
		if d := catalogDef(key); d != nil {
			return d.UntapOptOuts
		}
		return nil
	}
	CatalogUntapTypeChoices = func(key string) []UntapTypeChoice {
		if d := catalogDef(key); d != nil {
			return d.UntapTypeChoices
		}
		return nil
	}
	CatalogTurnSkipOffers = func(key string) []TurnSkipOffer {
		if d := catalogDef(key); d != nil {
			return d.TurnSkipOffers
		}
		return nil
	}
	CatalogCantBeCountered = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.CantBeCountered
	}
	CatalogCantBeCopied = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.CantBeCopied
	}
	CatalogCantBeCounteredIf = func(key string) SpellCondition {
		if d := catalogDef(key); d != nil {
			return d.CantBeCounteredIf
		}
		return nil
	}
	CatalogChoosesCreatureTypeAsCast = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.ChoosesCreatureTypeAsCast
	}
	CatalogCastTimeValues = func(key string) []CastTimeValue {
		if d := catalogDef(key); d != nil {
			return d.CastTimeValues
		}
		return nil
	}
	CatalogSpellDamageUnpreventable = func(key string) SpellCondition {
		if d := catalogDef(key); d != nil {
			return d.SpellDamageCantBePrevented
		}
		return nil
	}
	CatalogCounterShields = func(key string) []CounterShieldStatic {
		if d := catalogDef(key); d != nil {
			return d.SpellsCantBeCountered
		}
		return nil
	}
	CatalogManaPool = func(key string) []ManaPoolStatic {
		if d := catalogDef(key); d != nil {
			return d.ManaPool
		}
		return nil
	}
	CatalogPoisonTolerance = func(key string) int {
		if d := catalogDef(key); d != nil {
			return d.PoisonTolerance
		}
		return 0
	}
	CatalogSpeedUncapped = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.SpeedUncapped
		}
		return false
	}
	CatalogHandSize = func(key string) []HandSizeStatic {
		if d := catalogDef(key); d != nil {
			return d.HandSize
		}
		return nil
	}
	CatalogPlayerKeywords = func(key string) []string {
		if d := catalogDef(key); d != nil {
			return d.PlayerKeywords
		}
		return nil
	}
	CatalogPlayerKeywordsIf = func(key string) []PlayerKeywordIf {
		if d := catalogDef(key); d != nil {
			return d.PlayerKeywordsIf
		}
		return nil
	}
	CatalogPlayerLifeTotalLocked = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.PlayerLifeTotalLocked
	}
	CatalogPlayerLifeFloorOne = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.PlayerLifeFloorOne
	}
	CatalogPlayerLifeFloorOneIfCreature = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.PlayerLifeFloorOneIfCreature
	}
	CatalogDamageStaysThroughCleanup = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.DamageStaysThroughCleanup
	}
	CatalogDamageStaysScope = func(key string) (all, opponents bool) {
		d := catalogDef(key)
		if d == nil {
			return false, false
		}
		return d.CreaturesKeepDamageThroughCleanup, d.OpponentsCreaturesKeepDamageThroughCleanup
	}
	CatalogLoyaltyTwiceEachTurn = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.LoyaltyTwiceEachTurn
	}
	CatalogYourPlaneswalkersLoyaltyTwiceEachTurn = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.YourPlaneswalkersLoyaltyTwiceEachTurn
	}
	CatalogYouAssignAttackersDamage = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.YouAssignAttackersDamage
	}
	CatalogUnblockedAssignsToACreature = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.UnblockedAssignsToACreature
	}
	CatalogDividesAmongDefender = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.DividesAmongDefender
	}
	CatalogActivateAsThoughHaste = func(key string) bool {
		d := catalogDef(key)
		return d != nil && (d.ActivateAsThoughHaste || d.ActivateAsThoughHasteOthers)
	}
	CatalogActivateAsThoughHasteOthersOnly = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.ActivateAsThoughHasteOthers && !d.ActivateAsThoughHaste
	}
	CatalogExtraVote = func(key string) ExtraVote {
		if d := catalogDef(key); d != nil {
			return d.ExtraVote
		}
		return ExtraVoteNone
	}
	CatalogExtraVillainousChoice = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.OpponentsFaceVillainousChoicesAgain
	}
	CatalogCastsTogetherWith = func(key string) (string, string) {
		if d := catalogDef(key); d != nil {
			return d.CastsTogetherWith, d.CastsTogetherTypeLine
		}
		return "", ""
	}
	CatalogChoosesGuessOutcome = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.ChoosesGuessOutcome
	}
	CatalogControlsOpponentsSearches = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.ControlsOpponentsSearches
	}
	CatalogOpponentsSearchTopN = func(key string) int {
		if d := catalogDef(key); d != nil {
			return d.OpponentsSearchTopN
		}
		return 0
	}
	CatalogOpponentsCantSearch = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.OpponentsCantSearchLibraries
	}
	CatalogAttackingPlayerChoosesBlocks = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.AttackingPlayerChoosesBlocks
	}
	CatalogOpponentsCantCauseSearch = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.OpponentsCantCauseSearch
	}
	CatalogDrawsFromBottom = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.DrawsFromBottom
	}
	CatalogDrawsFromAnywhere = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.DrawsFromAnywhere
	}
	CatalogUnpreventableDamage = func(key string) []UnpreventableDamageStatic {
		if d := catalogDef(key); d != nil {
			return d.DamageCantBePrevented
		}
		return nil
	}
	CatalogPlayersCantBecomeMonarch = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.PlayersCantBecomeMonarch
	}
	CatalogCantGainLife = func(key string) []CantGainLifeStatic {
		if d := catalogDef(key); d != nil {
			return d.CantGainLife
		}
		return nil
	}
	CatalogDrawLimits = func(key string) []DrawLimitStatic {
		if d := catalogDef(key); d != nil {
			return d.DrawLimits
		}
		return nil
	}
	CatalogVentureLimits = func(key string) []VentureLimitStatic {
		if d := catalogDef(key); d != nil {
			return d.VentureLimits
		}
		return nil
	}
	CatalogDamageAsThough = func(key string) []DamageAsThoughStatic {
		if d := catalogDef(key); d != nil {
			return d.DamageAsThough
		}
		return nil
	}
	CatalogDamageLastLoyalty = func(key string) []DamageLastLoyaltyStatic {
		if d := catalogDef(key); d != nil {
			return d.DamageLastLoyalty
		}
		return nil
	}
	CatalogAnyColorSpend = func(key string) []AnyColorSpendStatic {
		if d := catalogDef(key); d != nil {
			return d.AnyColorSpend
		}
		return nil
	}
	CatalogTokenTreatments = func(key string) []TokenTreatment {
		if d := catalogDef(key); d != nil {
			return d.TokenTreatments
		}
		return nil
	}
	CatalogCastAs = func(key string) []CastAsPermission {
		if d := catalogDef(key); d != nil {
			return d.CastAs
		}
		return nil
	}
	CatalogLifeForMana = func(key string) []LifeForManaStatic {
		if d := catalogDef(key); d != nil {
			return d.LifeForMana
		}
		return nil
	}
	CatalogLegendRuleExemptions = func(key string) []LegendRuleExemption {
		if d := catalogDef(key); d != nil {
			return d.LegendRuleExemptions
		}
		return nil
	}
	CatalogZeroLoyaltyExemptions = func(key string) []ZeroLoyaltyExemption {
		if d := catalogDef(key); d != nil {
			return d.ZeroLoyaltyExemptions
		}
		return nil
	}
	CatalogOpponentEffectProtections = func(key string) []OpponentEffectProtection {
		if d := catalogDef(key); d != nil {
			return d.OpponentEffectProtections
		}
		return nil
	}
	CatalogTriggerTokenProtections = func(key string) []TriggerTokenProtection {
		if d := catalogDef(key); d != nil {
			return d.TriggerTokenProtections
		}
		return nil
	}
	CatalogGameEndGates = func(key string) []GameEndGate {
		if d := catalogDef(key); d != nil {
			return d.GameEndGates
		}
		return nil
	}
	CatalogCoinFlipRules = func(key string) []CoinFlipRule {
		if d := catalogDef(key); d != nil {
			return d.CoinFlipRules
		}
		return nil
	}
	CatalogDiceModifiers = func(key string) []DiceModifier {
		if d := catalogDef(key); d != nil {
			return d.DiceModifiers
		}
		return nil
	}
	CatalogWantsDistinctColors = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.WantsDistinctColors
	}
	CatalogWantsColors = func(key string) []string {
		if d := catalogDef(key); d != nil {
			return d.WantsColors
		}
		return nil
	}
	CatalogWantsColorCount = func(key string) int {
		if d := catalogDef(key); d != nil {
			return d.WantsColorCount
		}
		return 0
	}
	CatalogReadsManaSpent = func(key string) ManaSpentReads {
		if d := catalogDef(key); d != nil {
			return d.ReadsManaSpent
		}
		return 0
	}
	CatalogWantsManaFrom = func(key string) ManaSourceKinds {
		if d := catalogDef(key); d != nil {
			return d.WantsManaFrom
		}
		return 0
	}
	CatalogAdditionalLandPlays = func(key string) int {
		if d := catalogDef(key); d != nil {
			return d.AdditionalLandPlays
		}
		return 0
	}
	CatalogConditionalLandPlays = func(key string) ConditionalLandPlays {
		if d := catalogDef(key); d != nil {
			return d.ConditionalLandPlays
		}
		return ConditionalLandPlays{}
	}
	CatalogXMatters = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.XMatters
	}
	CatalogLoyaltyCostAdd = func(key string) int {
		if d := catalogDef(key); d != nil {
			return d.LoyaltyCostAdd
		}
		return 0
	}
	CatalogLoyaltyCostAddSubtype = func(key string) string {
		if d := catalogDef(key); d != nil {
			return d.LoyaltyCostAddSubtype
		}
		return ""
	}
	CatalogPromotesCommanderPartner = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.PromotesCommanderPartner
	}
	CatalogCommanderTaxInLife = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.CommanderTaxInLife
	}
	CatalogChosenPlayerCommanderLimit = func(key string) int {
		if d := catalogDef(key); d != nil {
			return d.ChosenPlayerCommanderLimit
		}
		return 0
	}
	CatalogSecretCommanders = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.SecretCommanders
	}
	CatalogOldCompanion = func(key string) bool {
		d := catalogDef(key)
		return d != nil && d.OldCompanion
	}
	CatalogOpponentCommanderDamageMultiplier = func(key string) int {
		if d := catalogDef(key); d != nil {
			return d.OpponentCommanderDamageMultiplier
		}
		return 0
	}
	CatalogMadnessLife = func(key string) int {
		if d := catalogDef(key); d != nil {
			return d.MadnessLife
		}
		return 0
	}
	CatalogDefinedX = func(key string) *DefinedX {
		if d := catalogDef(key); d != nil {
			return d.DefinedX
		}
		return nil
	}
	CatalogXCeiling = func(key string) *XCeiling {
		if d := catalogDef(key); d != nil {
			return d.XCeiling
		}
		return nil
	}
	CatalogXFloor = func(key string) int {
		if d := catalogDef(key); d != nil {
			return d.XFloor
		}
		return 0
	}
	CatalogCastPermissions = func(key string) []CastPermission {
		if d := catalogDef(key); d != nil {
			return d.CastPermissions
		}
		return nil
	}
	CatalogGatedCastPermissions = func(key string) []CastPermissionGate {
		if d := catalogDef(key); d != nil {
			return d.GatedCastPermissions
		}
		return nil
	}
	CatalogCastTimings = func(key string) []CastTimingRule {
		if d := catalogDef(key); d != nil {
			return d.CastTimings
		}
		return nil
	}
	CatalogSplitSecondGrants = func(key string) []SplitSecondGrant {
		if d := catalogDef(key); d != nil {
			return d.SplitSecondGrants
		}
		return nil
	}
	CatalogSelfAlternativeCosts = func(key string) []GrantedAlternativeCost {
		if d := catalogDef(key); d != nil {
			return d.SelfAlternativeCosts
		}
		return nil
	}
	CatalogSelfOptionalCosts = func(key string) []AdditionalCost {
		if d := catalogDef(key); d != nil {
			return d.SelfOptionalCosts
		}
		return nil
	}
	CatalogGrantedAlternativeCosts = func(key string) []GrantedAlternativeCost {
		if d := catalogDef(key); d != nil {
			return d.GrantedAlternativeCosts
		}
		return nil
	}
	CatalogChoosesCommanderColor = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.ChoosesCommanderColor
		}
		return false
	}
	CatalogMulliganExileHand = func(key string) bool {
		if d := catalogDef(key); d != nil {
			return d.MulliganExileHand
		}
		return false
	}
	CatalogOpeningHand = func(key string) *OpeningHandAction {
		if d := catalogDef(key); d != nil {
			return d.OpeningHand
		}
		return nil
	}
	CatalogDiscardByOpponent = func(key string) (DiscardByOpponentKind, DiscardByOpponentKind) {
		if d := catalogDef(key); d != nil {
			return d.DiscardByOpponent, d.DiscardByOpponentForHand
		}
		return DiscardByOpponentNone, DiscardByOpponentNone
	}
	CatalogLibraryTopVisibleWhen = func(key string) Designation {
		if d := catalogDef(key); d != nil {
			return d.LibraryTopVisibleWhen
		}
		return Designation{}
	}
	CatalogLibraryTopVisibleIf = func(key string) func(Card) bool {
		if d := catalogDef(key); d != nil {
			return d.LibraryTopVisibleIf
		}
		return nil
	}
	CatalogLibraryTopVisible = func(key string) LibraryTopVisibility {
		if d := catalogDef(key); d != nil {
			return d.LibraryTopVisible
		}
		return LibraryTopHidden
	}
	CatalogHandsRevealed = func(key string) HandRevealScope {
		if d := catalogDef(key); d != nil {
			return d.HandsRevealed
		}
		return HandRevealNone
	}
	CatalogTokenText = func(key string) string {
		if d := catalogDef(key); d != nil {
			return d.TokenText
		}
		return ""
	}
}
