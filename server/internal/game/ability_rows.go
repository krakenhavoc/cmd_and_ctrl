package game

import (
	"fmt"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ability_rows.go — #2219: the abilities an art tile names in its
// chips. A tile has no rules text, so the server lists what the object
// can do, by kind, with a short label for each, and the client counts
// them (⚡ triggered, ◆ static, ↻ activated). The client never reads
// oracle text.
//
// What a row is. One declaration in the catalog: an entry of a
// CardDef's Triggered or Activated list, an entry of its Static list,
// or an entry of one of the other slots that hold a static ability of
// the object (a cost reduction, a replacement effect, "your opponents
// can't gain life"). staticRowSlots names those slots, and
// TestEveryCardDefSlotIsClassifiedForAbilityRows keeps the list
// complete: a new CardDef field fails until it is placed.
//
// Current, not printed. The rows are the object's abilities right
// now, read through the accessors the engine itself uses:
//
//   - a CR 613.1f removal ("loses all abilities") takes the object's
//     own rows, and a layer-6 grant the layer pass let survive is
//     listed (catalogAbilityKeyOf, the same key the trigger harvest
//     and the activation path read);
//   - an ADR 0071 designation gate is applied, so a Case's solved
//     ability appears when it is solved;
//   - a face-down permanent has no rows (CR 708.2).
//
// Off the battlefield the object has no layered characteristic, so the
// rows are what the card prints — which is what a hand tile wants.
//
// Keyword abilities are left out. Their own chips (`abilities`,
// `protection`) already show them, or the keyword says what the row
// does: a trigger with a Keyword (prowess, cascade, ward), a static that
// is a keyword line (StaticAbility.Keywords: a station card's "{N+} |
// Flying"; Spec.PrintedKeywords are no static at all, #4236), and the
// activated keyword abilities whose whole meaning is the keyword
// (equip, crew, cycling — IsKeywordActivatedAbility). An ability that
// only borrows a keyword's frame for its own effect ("Exhaust — {4}:
// Earthbend 4", "Boast — …") is the card's own and is counted.
//
// Mana abilities are left out as well: ADR 0105's drop pip and the
// mana menu are their surface, and a mana row on every land would be
// the noise ADR 0105 §4 refused.

// AbilityRowKind is a row's chip: one of the three below.
type AbilityRowKind string

const (
	AbilityRowTriggered AbilityRowKind = "triggered"
	AbilityRowStatic    AbilityRowKind = "static"
	AbilityRowActivated AbilityRowKind = "activated"
)

// AbilityRow is one non-keyword ability of an object.
type AbilityRow struct {
	Kind AbilityRowKind
	// Label is the row's player-facing text: a triggered row's Key and
	// an activated row's Label (the names a stack item carries), a
	// static slot's own Label, with the object's name dropped from the
	// front ("Inferno Titan — 3 damage…" reads "3 damage…"). A row the
	// catalog gives no text is described by what it is ("Replacement
	// effect", "Power/toughness effect").
	Label string
	// Purpose is the row's declared purpose (ADR 0126 §6): a triggered
	// row's TriggeredAbility.Purpose, an activated row's
	// ActivatedAbilityShape.Purpose. Zero for a static row and for a
	// row that declares none.
	Purpose Purpose
	// Exert is the triggered row's TriggeredAbility.Exert (ADR 0130's
	// amendment of 2026-10-07): "linked", "payoff" or empty.
	Exert ExertRow
	// Dies is the triggered row's TriggeredAbility.Dies (#6611): the row
	// triggers when its own object dies.
	Dies bool
	// DamagedPayoff is the triggered row's TriggeredAbility.DamagedPayoff
	// (#7099): the row pays when its own object is dealt damage.
	DamagedPayoff bool
	// Enters is the triggered row's TriggeredAbility.Enters (#7637): the
	// row triggers only as its own object enters.
	Enters bool
	// OwnEntry is the triggered row's TriggeredAbility.OwnEntry (#8498):
	// the row triggers on its own object entering beside another event
	// ("whenever ~ enters or attacks"). The bot reads it for the cards an
	// enters-or-attacks row mills its controller as the permanent enters
	// (#8706: Blight Titan).
	OwnEntry bool
	// HostTrigger is the event of the equipped creature an Equipment's
	// triggered row waits for, read off what the row watches (#7669,
	// host_trigger.go). Empty on every other row.
	HostTrigger HostTrigger
	// EntersTreasures is the triggered row's
	// TriggeredAbility.EntersTreasures (#7871): the untapped Treasures it
	// is sure to make as its own object enters.
	EntersTreasures int
	// DeathTreasures is the triggered row's
	// TriggeredAbility.DeathTreasures (judged84): the untapped Treasures
	// its death payoff is sure to make each time it resolves.
	DeathTreasures int
	// Chaos is true on a plane's chaos ability (CR 311.7, #8337): a
	// triggered row that "chaos ensues" triggers, read off what the row
	// watches (IsChaosEnsuesRow), so no card declares it.
	Chaos bool
	// Landfall is true on a triggered row that triggers as a land enters
	// under its controller's control ("landfall — whenever a land you
	// control enters", #8300), read off the row's declared EntryWatch
	// (IsLandfallRow), so no card declares it.
	Landfall bool
	// TapsArtifacts is a static row's ReplacementEffect.TapsArtifacts
	// (#7871): whose artifacts, Treasures included, it makes enter tapped.
	TapsArtifacts ArtifactTapWhose
	// Spent is true on a triggered row of a permanent on the battlefield
	// that has had its one chance to trigger (#7619): it triggers only as
	// its object is cast, enters or is turned face up. A face-down
	// permanent lists no rows at all, so this never says what one is.
	Spent bool
	// SacrificeOutlet is true on an activated row whose whole cost is
	// sacrificing one creature, and perhaps paying life: Carrion
	// Feeder's and Viscera Seer's "Sacrifice a creature:" (#6610). It
	// is read off the row's cost, so the catalog declares nothing, and
	// says the row can turn every creature its controller has into a
	// death this turn without mana.
	SacrificeOutlet bool
	// SacrificeSelf is true on an activated row whose cost sacrifices its
	// own source (ActivatedAbility.Cost.SacrificeSelf, #8495): Wayfarer's
	// Bauble's "{2}, {T}, Sacrifice this artifact:", a Clue's draw. It is
	// read off the row's cost, so the catalog declares nothing, and says
	// that using the row ends the permanent.
	SacrificeSelf bool
	// LocksOpponentsOnYourTurn is true on the static row of "your
	// opponents can't cast spells during your turn" (#6696, Dragonlord
	// Dromoka), read off CastRestriction.LocksOpponentsOnYourTurn.
	LocksOpponentsOnYourTurn bool
	// StopsDeaths is a static row's ReplacementEffect.StopsDeaths or
	// TriggerSuppressor.StopsDeaths (death_stops.go): whose creatures it
	// keeps from dying, or from triggering anything when they do.
	StopsDeaths DeathStop
	// Discounts is a static row's CostModifier.Discounts
	// (spell_discount.go): which of its controller's spells it makes
	// cheaper.
	Discounts SpellDiscount
	// GrantsKeywords is a static row's StaticAbility.GrantsKeywords
	// (#7498, ADR 0242): the keywords it gives other creatures, read off
	// the card wherever it is (#7901: Whip of Erebos's team lifelink, on
	// the card in hand). Nil for every other row.
	GrantsKeywords []string
	// InGraveyard is true on a row that functions while its card is in a
	// graveyard (CR 113.6, #9054): Bridge from Below's triggers,
	// Bloodghast's landfall return, Reassembling Skeleton's "{1}{B}:
	// Return this card", a Static-list row that declares the graveyard.
	// Read off the ability's
	// declared zones, so the catalog declares nothing more; a trigger on
	// the card's own arrival there (TriggeredAbility.OwnArrival) is not
	// one, since it has fired by then.
	InGraveyard bool
	// Generic is true when the catalog gave the row no wording and Label
	// is only what kind of effect it is ("Replacement effect"). Never on
	// the wire: it is how a test counts the rows still waiting for a
	// label (#2410).
	Generic bool
}

// AbilityRowsOf lists the object's non-keyword triggered, static and
// activated abilities right now, in that order. Nil for an object with
// none — an uncatalogued card, a vanilla creature, a face-down
// permanent.
func AbilityRowsOf(c Card) []AbilityRow { return abilityRowsOf(&c, false) }

// AbilityRowsOnBattlefield is AbilityRowsOf for an object that is on
// the battlefield. It leaves out the rows that were spent as the object
// entered (#2410): "This land enters tapped" is a CR 614.12 replacement
// that applied as the land came in, so a tapland already in play has
// nothing left for the ◆ chip to name. Off the battlefield (the hand
// tile) the same replacement is still a promise about the future, so
// AbilityRowsOf keeps it.
func AbilityRowsOnBattlefield(c Card) []AbilityRow { return abilityRowsOf(&c, true) }

// AbilityRowsOfPtr and AbilityRowsOnBattlefieldPtr are the two without
// the receiver copy (#2113).
func AbilityRowsOfPtr(c *Card) []AbilityRow { return abilityRowsOf(c, false) }

func AbilityRowsOnBattlefieldPtr(c *Card) []AbilityRow { return abilityRowsOf(c, true) }

func abilityRowsOf(c *Card, onBattlefield bool) []AbilityRow {
	if c.faceDownPermanent() {
		return nil
	}
	names := abilityRowNames(c)
	var out []AbilityRow
	for _, t := range triggersOf(c) {
		// Cumulative upkeep keeps its row (#3869): it has no keyword
		// chip, because it is not a canonicalKeywords token, so the row
		// is where the tile shows it — as it did before the trigger
		// carried a Keyword.
		// So does backup (#5651), for the same reason, and because the
		// row is where the tile says how many counters and which
		// abilities.
		// So does fading (#9465): its one trigger is all there is to say
		// that the permanent leaves. Vanishing's upkeep row stays off, since
		// its sacrifice row carries no Keyword and is listed.
		if t.Keyword != "" && t.Keyword != KeywordCumulativeUpkeep && t.Keyword != KeywordBackup && t.Keyword != KeywordFading {
			continue
		}
		label, generic := abilityRowText(t.Key, names, "Triggered ability")
		out = append(out, AbilityRow{Kind: AbilityRowTriggered, Label: label, Generic: generic, Purpose: t.Purpose, Exert: t.Exert, Dies: t.Dies, DamagedPayoff: t.DamagedPayoff, Enters: t.Enters, OwnEntry: t.OwnEntry, Spent: onBattlefield && (t.Enters || t.TurnedUp || t.FromStack), HostTrigger: hostTriggerOf(c, &t), EntersTreasures: t.EntersTreasures, DeathTreasures: t.DeathTreasures, Chaos: IsChaosEnsuesRow(t, c), Landfall: IsLandfallRow(t), InGraveyard: zonesHaveGraveyard(t.Zones) && !t.OwnArrival})
	}
	out = appendStaticRows(out, c, names, onBattlefield)
	for _, a := range activatedAbilitiesOf(c) {
		if IsKeywordActivatedAbility(a) {
			continue
		}
		label, generic := abilityRowText(a.Label, names, "Activated ability")
		out = append(out, AbilityRow{Kind: AbilityRowActivated, Label: label, Generic: generic, Purpose: a.Purpose, SacrificeOutlet: sacrificeOutletRow(a), SacrificeSelf: a.Cost.SacrificeSelf, InGraveyard: zonesHaveGraveyard(a.Zones)})
	}
	return out
}

// zonesHaveGraveyard reports whether an ability's declared zones include
// the graveyard (AbilityRow.InGraveyard).
func zonesHaveGraveyard(zs []ZoneKind) bool {
	for _, z := range zs {
		if z == ZoneGraveyard {
			return true
		}
	}
	return false
}

// appendStaticRows adds the object's static rows: its Static list, then
// each slot in staticRowSlots, in CardDef order.
func appendStaticRows(out []AbilityRow, c *Card, names []string, onBattlefield bool) []AbilityRow {
	d := catalogDef(catalogAbilityKeyOf(c))
	if d == nil {
		return out
	}
	statics := activeOnly(c, c.withoutPTCDA(d.Static), func(s StaticAbility) Designation { return s.ActiveWhen })
	for _, s := range statics {
		// A keyword row is on the keyword chips already, and a
		// ContinuesAfterRemoval row is the later-layer half of an
		// ability another row starts (ADR 0067 §2): one ability, one
		// row.
		if len(s.Keywords) > 0 || s.ContinuesAfterRemoval {
			continue
		}
		label, generic := abilityRowText(s.Label, names, staticLayerLabel(s))
		if generic {
			// A granted-ability bundle carries the text of what it
			// gives (ADR 0093): say that rather than only "Grants
			// abilities" (#2410).
			if text := grantedTextOf(s); text != "" {
				label, generic = "Grants: "+text, false
			}
		}
		out = append(out, AbilityRow{Kind: AbilityRowStatic, Label: label, Generic: generic, InGraveyard: zonesHaveGraveyard(s.Zones)})
	}
	def := reflect.ValueOf(d).Elem()
	for i, slot := range staticRowSlots {
		out = slot.appendRows(out, c, def.Field(staticRowSlotIndex[i]), names, onBattlefield)
	}
	return out
}

// grantedTextOf joins the printed text of the bundles a static grants,
// or "" when any of them has none.
func grantedTextOf(s StaticAbility) string {
	if len(s.GrantAbilities) == 0 {
		return ""
	}
	texts := make([]string, 0, len(s.GrantAbilities))
	for _, k := range s.GrantAbilities {
		t := strings.TrimSpace(GrantTextFor(k))
		if t == "" {
			return ""
		}
		texts = append(texts, t)
	}
	return strings.Join(texts, " ")
}

// staticLayerLabel describes a Static row that declares no Label by
// what CR 613.1 calls the effect it generates.
func staticLayerLabel(s StaticAbility) string {
	switch s.Layer {
	case Layer1Copy:
		return "Copy effect"
	case Layer2Control:
		return "Control-changing effect"
	case Layer3Text:
		return "Text-changing effect"
	case Layer4Type:
		return "Type-changing effect"
	case Layer5Color:
		return "Color-changing effect"
	case Layer6Ability:
		switch {
		case s.RemovesAbilities:
			return "Removes abilities"
		case len(s.GrantAbilities) > 0:
			return "Grants abilities"
		}
		return "Ability-changing effect"
	case Layer7PT:
		return "Power/toughness effect"
	}
	return "Static ability"
}

// staticRowSlot is one CardDef slot whose entries are static abilities
// of the object.
type staticRowSlot struct {
	field string
	// fallback describes an entry that has no Label of its own (or
	// whose Label is only the card's name).
	fallback string
	// ownLabel reads each entry's Label field. False for a slot whose
	// Label is not a sentence a player reads (BlockRule's is the
	// clause's tail, "creatures with greater power").
	ownLabel bool
	// nestedLabel names a struct field of each entry that holds the
	// entry's wording instead of the entry itself (a gated cast
	// permission's Permission).
	nestedLabel string
	// label, when set, answers for a slot that is not a list of
	// structs: a bool, a count, a keyword list. It returns one label per
	// row, nil for none.
	label func(v reflect.Value) []string
	// elemLabel words one entry of a list slot whose entries have no
	// Label of their own but may carry ActiveWhen (a granted
	// alternative cost behind a Room door, #3174), so the gate still
	// applies row by row.
	elemLabel func(e reflect.Value) string
}

// staticRowSlots is every CardDef slot, other than Static, that holds
// a static ability of the object, in CardDef order. Each entry of a
// list slot is one row. A slot's entries are designation-gated when
// their type declares ActiveWhen.
var staticRowSlots = []staticRowSlot{
	{field: "AttachOnlyTo", label: attachOnlyToRows},
	{field: "Replacements", fallback: "Replacement effect", ownLabel: true},
	{field: "EntersWithCountersFromCast", label: entersWithCountersRows},
	{field: "TriggerDoublers", fallback: "Abilities trigger an additional time", ownLabel: true},
	{field: "TriggerSuppressors", fallback: "Stops abilities from triggering", ownLabel: true},
	{field: "SpellsYouCastHaveDelve", label: boolRow("Spells you cast have delve.")},
	{field: "FirstSpellHasAssist", label: boolRow("The first spell you cast during each of your turns has assist.")},
	{field: "JumpStartSpellsArentExiled", label: boolRow("Spells you cast with jump-start aren't exiled.")},
	{field: "CastableFromLibraryTop", label: boolRow("As long as this card is the top card of your library, you may look at it any time and you may cast it.")},
	{field: "AsYouCascadePutALand", label: boolRow("As you cascade, you may put a land card from among the exiled cards onto the battlefield tapped.")},
	{field: "SplitSecondGrants", fallback: "Your spells have split second", ownLabel: true},
	{field: "SplitSecondIfKicked", label: boolRow("If this spell was kicked, it has split second.")},
	{field: "ActivatesOpponentsArtifacts", fallback: "You may activate abilities of artifacts your opponents control as though you control them", ownLabel: true},
	{field: "PlayersCantCommitCrimes", label: boolRow("Players can't commit crimes.")},
	{field: "CantAttackWithOddNumber", label: boolRow("You can't attack with an odd number of creatures.")},
	{field: "GrantedOptionalCosts", fallback: "Spells you cast have an additional cost", ownLabel: true},
	{field: "GrantedTapCosts", fallback: "Spells you cast have convoke", ownLabel: true},
	{field: "CostModifiers", fallback: "Cost-changing effect", ownLabel: true},
	{field: "ExhaustPermissions", fallback: "Exhaust abilities can be activated again", ownLabel: true},
	{field: "BoastLimits", fallback: "Creatures can boast more than once each turn", ownLabel: true},
	{field: "PowerUpExtras", fallback: "Power-up abilities can be activated an additional time", ownLabel: true},
	{field: "AttackTaxes", fallback: "Attack tax", ownLabel: true},
	{field: "BlockTaxes", fallback: "Block tax", ownLabel: true},
	{field: "EquipCostAlternatives", fallback: "Equip abilities may cost {0}", ownLabel: true},
	{field: "CyclingCostAlternatives", fallback: "Cycling may cost {0}", ownLabel: true},
	{field: "UnearthCostAlternatives", fallback: "Unearth may cost {0}", ownLabel: true},
	{field: "TargetTaxes", fallback: "Targeting tax", ownLabel: true},
	{field: "CastWhileSearchingLibrary", label: boolRow("While you're searching your library, you may cast this card from your library.")},
	{field: "SearchAdmitsSelf", label: boolRow("As you search your library for one or more cards, you may choose this card as one of those cards.")},
	{field: "ImposedSacrifices", fallback: "Costs an additional sacrifice", ownLabel: true},
	{field: "BlockRules", label: blockRuleRows},
	{field: "AttackLimits", label: attackLimitRows},
	{field: "DealtDamageCantBeRegenerated", fallback: "Creatures it damaged can't be regenerated", ownLabel: true},
	// #6209: Ogre Enforcer's clause is a static of the creature itself,
	// and its own wording rides the slot.
	{field: "SingleSourceLethalOnly", fallback: "Can't be destroyed by lethal damage from two sources", ownLabel: true},
	{field: "ExertOnAttack", fallback: "You may exert this creature as it attacks."},
	{field: "HexproofBypasses", label: hexproofBypassRows},
	{field: "WardSuppressions", fallback: "Stops ward from triggering"},
	{field: "TargetingRestrictions", fallback: "Targeting restriction", ownLabel: true},
	{field: "SpecialActionGrants", label: specialActionGrantRows},
	{field: "UntapStep", fallback: "Untaps during other untap steps", ownLabel: true},
	{field: "UntapStepRestrictions", fallback: "Untap restriction", ownLabel: true},
	{field: "CounterRemovalLocks", fallback: "Counters can't be removed", ownLabel: true},
	{field: "UntapCaps", fallback: "Limits untapping", ownLabel: true},
	{field: "UntapOptOuts", fallback: "May choose not to untap", ownLabel: true},
	{field: "UntapTypeChoices", fallback: "Untap only a chosen card type", ownLabel: true},
	{field: "TurnSkipOffers", fallback: "May skip your turn", ownLabel: true},
	{field: "DrawStep", fallback: "Extra draw", ownLabel: true},
	{field: "CastRestrictions", fallback: "Casting restriction", ownLabel: true},
	{field: "LandPlayRestrictions", fallback: "Land-play restriction", ownLabel: true},
	{field: "TurnFaceUpRestrictions", fallback: "Stops permanents being turned face up", ownLabel: true},
	{field: "EntryRestrictions", fallback: "Can't enter the battlefield", ownLabel: true},
	{field: "ActivationRestrictions", fallback: "Activation restriction", ownLabel: true},
	{field: "ActivationTimings", fallback: "Changes when abilities can be activated", ownLabel: true},
	{field: "SpellsCantBeCountered", fallback: "Spells can't be countered", ownLabel: true},
	{field: "HandSize", label: handSizeRows},
	{field: "PoisonTolerance", label: poisonToleranceRows},
	{field: "SpeedUncapped", label: speedUncappedRows},
	{field: "ManaPool", label: manaPoolRows},
	{field: "PlayerKeywords", label: playerKeywordRows},
	{field: "PlayerKeywordsIf", fallback: "Gives you an ability some of the time", ownLabel: true},
	{field: "PlayerLifeTotalLocked", label: boolRow("Your life total can't change.")},
	{field: "PlayerLifeFloorOne", label: boolRow("Damage that would reduce your life total to less than 1 reduces it to 1 instead.")},
	{field: "PlayerLifeFloorOneIfCreature", label: boolRow("If you control a creature, damage that would reduce your life total to less than 1 reduces it to 1 instead.")},
	{field: "CreaturesKeepDamageThroughCleanup", label: boolRow("Damage isn't removed from creatures during cleanup steps.")},
	{field: "OpponentsCreaturesKeepDamageThroughCleanup", label: boolRow("Damage isn't removed from creatures your opponents control during cleanup steps.")},
	{field: "DamageStaysThroughCleanup", label: boolRow("Damage isn't removed from this creature during cleanup steps.")},
	{field: "LoyaltyTwiceEachTurn", label: boolRow("You may activate its loyalty abilities twice each turn rather than only once.")},
	{field: "YourPlaneswalkersLoyaltyTwiceEachTurn", label: boolRow("You may activate the loyalty abilities of planeswalkers you control twice each turn rather than only once.")},
	{field: "YourPlaneswalkersLoyaltyTwiceWhileEnteredThisTurn", label: boolRow("As long as it entered this turn, you may activate the loyalty abilities of planeswalkers you control twice this turn rather than only once.")},
	{field: "YouAssignAttackersDamage", label: boolRow("Rather than the attacking player, you assign the combat damage of each creature attacking you. You can divide that creature's combat damage as you choose among any of the creatures blocking it.")},
	{field: "UnblockedAssignsToACreature", label: boolRow("If this creature is unblocked, you may have it assign its combat damage to a creature defending player controls.")},
	{field: "DividesAmongDefender", label: boolRow("You may assign this creature's combat damage divided as you choose among defending player and/or any number of creatures they control.")},
	{field: "ActivateAsThoughHaste", label: boolRow("You may activate abilities of creatures you control as though those creatures had haste.")},
	{field: "ActivateAsThoughHasteOthers", label: boolRow("You may activate abilities of other creatures you control as though those creatures had haste.")},
	{field: "FullTextOfTopGraveyardCreature", label: fullTextRows},
	{field: "EnchantedIsCopyOf", label: enchantedCopyRows},
	{field: "ExtraVote", label: extraVoteRows},
	{field: "OpponentsFaceVillainousChoicesAgain", label: boolRow("If an opponent would face a villainous choice, they face that choice an additional time.")},
	{field: "ChoosesGuessOutcome", label: boolRow("If you would guess a card, instead just choose the outcome you want.")},
	{field: "ControlsOpponentsSearches", label: boolRow("You control your opponents while they're searching their libraries, and they exile each card they find. You may play those cards.")},
	{field: "OpponentsSearchTopN", label: searchTopNRows},
	{field: "OpponentsCantSearchLibraries", label: boolRow("Your opponents can't search libraries.")},
	{field: "PlayersCantSearchLibraries", label: boolRow("Players can't search libraries.")},
	{field: "AttackingPlayerChoosesBlocks", label: boolRow("The attacking player chooses how each creature blocks each combat.")},
	{field: "OpponentsCantCauseSearch", label: boolRow("Spells and abilities your opponents control can't cause their controller to search their library.")},
	{field: "DrawsFromBottom", label: boolRow("You draw cards from the bottom of your library rather than the top.")},
	{field: "DrawsFromAnywhere", label: boolRow("You may draw cards from anywhere in your library.")},
	{field: "DamageCantBePrevented", label: unpreventableDamageRows},
	{field: "CantGainLife", fallback: "Life can't be gained", ownLabel: true},
	{field: "PlayersCantBecomeMonarch", label: boolRow("Players can't become the monarch.")},
	{field: "DrawLimits", fallback: "Limits how many cards players draw", ownLabel: true},
	{field: "VentureLimits", fallback: "Limits how often opponents venture into the dungeon", ownLabel: true},
	{field: "DamageAsThough", fallback: "Changes how damage is dealt", ownLabel: true},
	{field: "AnyColorSpend", label: anyColorSpendRows},
	{field: "CastAs", label: castAsRows},
	{field: "TokenTreatments", label: tokenTreatmentRows},
	{field: "LifeForMana", fallback: "Lets you pay life for mana", ownLabel: true},
	{field: "LegendRuleExemptions", label: legendRuleExemptionRows},
	{field: "ZeroLoyaltyExemptions", fallback: "Planeswalkers aren't put into graveyards for having 0 loyalty", ownLabel: true},
	{field: "DamageLastLoyalty", fallback: "Damage can't remove a planeswalker's last loyalty counter", ownLabel: true},
	{field: "OpponentEffectProtections", fallback: "Opponents' effects can't make you discard or sacrifice", ownLabel: true},
	{field: "TriggerTokenProtections", fallback: "Your triggered abilities can't make you sacrifice or exile your creature tokens", ownLabel: true},
	{field: "GameEndGates", label: gameEndGateRows},
	{field: "GameActionReplacements", label: gameActionReplacementRows},
	{field: "CoinFlipRules", fallback: "Coin flips come up heads", ownLabel: true},
	{field: "DiceModifiers", fallback: "Lets you change dice results", ownLabel: true},
	{field: "AdditionalLandPlays", label: additionalLandPlayRows},
	{field: "ConditionalLandPlays", label: conditionalLandPlayRows},
	{field: "CastPermissions", fallback: "Lets you play cards from another zone", ownLabel: true},
	{field: "GatedCastPermissions", fallback: "Lets you play cards from another zone", ownLabel: true, nestedLabel: "Permission"},
	{field: "CastTimings", fallback: "Changes when spells can be cast", ownLabel: true},
	{field: "GrantedAlternativeCosts", elemLabel: grantedAlternativeCostRow},
	{field: "LibraryTopVisible", label: libraryTopRows},
	{field: "HandsRevealed", label: handsRevealedRows},
	{field: "RevealsChosenPlayersDraws", label: revealsChosenPlayersDrawsRows},
	// S8-15: Triple Threat's and Spice Rack's statics.
	{field: "OpponentCommanderDamageMultiplier", label: opponentCommanderDamageMultiplierRows},
	// S10-03: Command From the Shadows' static, on a face-up conspiracy.
	{field: "SecretCommanders", label: boolRow("Players play with each of their commanders face down and secret until they cast them for the first time.")},
	{field: "ChosenPlayerCommanderLimit", label: chosenPlayerCommanderLimitRows},
	{field: "RevealsEveryPlayersDraws", label: revealsEveryPlayersDrawsRows},
	{field: "AttackOnlyNearestOpponentInChosenDirection", label: boolRow("Each player may attack only the nearest opponent in the chosen direction and planeswalkers controlled by that opponent.")},
	{field: "LooksAtFaceDownCreatures", label: boolRow("You may look at face-down creatures your opponents control any time.")},
	{field: "PowerPerShorterCreature", label: powerPerShorterCreatureRows},
	{field: "OpponentsCantRemovePoisonCounters", label: boolRow("Your opponents can't remove poison counters.")},
	{field: "InvertsUntilEndOfTurnPumps", label: boolRow("If a creature would get + some amount of power or toughness until end of turn, instead it gets - that amount of power or toughness.")},
}

// staticRowSlotIndex is each staticRowSlots entry's field index in
// CardDef, resolved once: a slot naming no field is a programming error
// and stops the boot.
var staticRowSlotIndex = func() []int {
	t := reflect.TypeOf(CardDef{})
	idx := make([]int, len(staticRowSlots))
	for i, slot := range staticRowSlots {
		f, ok := t.FieldByName(slot.field)
		if !ok {
			panic("game: staticRowSlots names no CardDef field " + slot.field)
		}
		idx[i] = f.Index[0]
	}
	return idx
}()

var designationType = reflect.TypeOf(Designation{})

var deathStopType = reflect.TypeOf(DeathStop{})

var spellDiscountType = reflect.TypeOf(SpellDiscount{})

var stringsType = reflect.TypeOf([]string(nil))

// appendRows adds one slot's rows.
func (s staticRowSlot) appendRows(out []AbilityRow, c *Card, v reflect.Value, names []string, onBattlefield bool) []AbilityRow {
	if !v.IsValid() || v.IsZero() {
		return out
	}
	if s.label != nil {
		for _, l := range s.label(v) {
			out = append(out, AbilityRow{Kind: AbilityRowStatic, Label: l})
		}
		return out
	}
	if v.Kind() != reflect.Slice {
		return append(out, AbilityRow{Kind: AbilityRowStatic, Label: s.fallback, Generic: !strings.HasSuffix(s.fallback, ".")})
	}
	for i := 0; i < v.Len(); i++ {
		e := v.Index(i)
		label := ""
		locks := false
		var stops DeathStop
		var discounts SpellDiscount
		var taps ArtifactTapWhose
		var grants []string
		if e.Kind() == reflect.Struct {
			if f := e.FieldByName("GrantsKeywords"); f.IsValid() && f.Type() == stringsType {
				grants = f.Interface().([]string)
			}
			if f := e.FieldByName("StopsDeaths"); f.IsValid() && f.Type() == deathStopType {
				stops = f.Interface().(DeathStop)
			}
			if f := e.FieldByName("Discounts"); f.IsValid() && f.Type() == spellDiscountType {
				discounts = f.Interface().(SpellDiscount)
			}
			if gate := e.FieldByName("ActiveWhen"); gate.IsValid() && gate.Type() == designationType {
				if d := gate.Interface().(Designation); d.IsGate() && !d.Active(*c) {
					continue
				}
			}
			// #2410: a replacement that applied as the object entered is
			// spent once it is on the battlefield.
			if onBattlefield {
				if spent := e.FieldByName("EntryOnly"); spent.IsValid() && spent.Kind() == reflect.Bool && spent.Bool() {
					continue
				}
			}
			if s.elemLabel != nil {
				label = s.elemLabel(e)
			} else if s.ownLabel {
				holder := e
				if s.nestedLabel != "" {
					holder = e.FieldByName(s.nestedLabel)
				}
				if holder.IsValid() && holder.Kind() == reflect.Struct {
					if f := holder.FieldByName("Label"); f.IsValid() && f.Kind() == reflect.String {
						label = f.String()
					}
				}
			}
			// #2410: a replacement's RowLabel is wording written for the
			// chip, and wins over the CR 616 prompt header in Label.
			if f := e.FieldByName("RowLabel"); f.IsValid() && f.Kind() == reflect.String && f.String() != "" {
				label = f.String()
			}
			if r, ok := e.Interface().(CastRestriction); ok {
				locks = r.LocksOpponentsOnYourTurn
			}
			if r, ok := e.Interface().(ReplacementEffect); ok {
				taps = r.TapsArtifacts
			}
		}
		text, generic := abilityRowText(label, names, s.fallback)
		out = append(out, AbilityRow{Kind: AbilityRowStatic, Label: text, Generic: generic, StopsDeaths: stops, TapsArtifacts: taps, Discounts: discounts, GrantsKeywords: grants, LocksOpponentsOnYourTurn: locks})
	}
	return out
}

// fullTextRows labels a printed full-text static (#6233, CR 612.6).
func fullTextRows(v reflect.Value) []string {
	if v.Kind() == reflect.Pointer && !v.IsNil() {
		return []string{"As long as the top card of your graveyard is a creature card, this creature has the full text of that card."}
	}
	return nil
}

// enchantedCopyRows labels an Aura's static copy (S9-10, Ensoul Ring).
func enchantedCopyRows(v reflect.Value) []string {
	ec, _ := v.Interface().(*EnchantedCopy)
	if ec == nil {
		return nil
	}
	if ec.Label == "" {
		return []string{"Enchanted permanent is a copy of another card."}
	}
	return []string{ec.Label}
}

func boolRow(label string) func(reflect.Value) []string {
	return func(v reflect.Value) []string {
		if v.Kind() == reflect.Bool && v.Bool() {
			return []string{label}
		}
		return nil
	}
}

// attachOnlyToRows is the AttachOnlyTo slot's row (#5846): "Can be
// attached only to a legendary creature." from the clause's label.
func attachOnlyToRows(v reflect.Value) []string {
	spec, _ := v.Interface().(*TargetSpec)
	if spec == nil {
		return nil
	}
	if spec.Label == "" {
		return []string{"Can be attached only to some objects"}
	}
	return []string{"Can be attached only to " + spec.Label + "."}
}

// searchTopNRows is the OpponentsSearchTopN slot's row (#6090).
func searchTopNRows(v reflect.Value) []string {
	if n := v.Int(); n > 0 {
		return []string{fmt.Sprintf("If an opponent would search a library, that player searches the top %d cards of that library instead.", n)}
	}
	return nil
}

// poisonToleranceRows is the PoisonTolerance slot's row (S82 gap7 f053).
func poisonToleranceRows(v reflect.Value) []string {
	if n := v.Int(); n > 0 {
		return []string{fmt.Sprintf("Poison Tolerance +%d (It takes %d additional poison counters for you to lose the game to poison.)", n, n)}
	}
	return nil
}

// speedUncappedRows is the SpeedUncapped slot's row (Gomif, Fast Racer).
func speedUncappedRows(v reflect.Value) []string {
	if v.Bool() {
		return []string{"Your speed can increase beyond 4. (You're still at max speed at 4 or greater.)"}
	}
	return nil
}

// extraVoteRows is the ExtraVote slot's row (ADR 0146).
func extraVoteRows(v reflect.Value) []string {
	switch ExtraVote(v.Int()) {
	case ExtraVoteYouGet:
		return []string{"While voting, you get an additional vote."}
	case ExtraVoteYouMay:
		return []string{"While voting, you may vote an additional time."}
	}
	return nil
}

func playerKeywordRows(v reflect.Value) []string {
	kws, _ := v.Interface().([]string)
	out := make([]string, 0, len(kws))
	for _, kw := range kws {
		out = append(out, "You have "+kw+".")
	}
	return out
}

func additionalLandPlayRows(v reflect.Value) []string {
	n, _ := v.Interface().(int)
	switch {
	case n == 1:
		return []string{"You may play an additional land on each of your turns."}
	case n > 1:
		return []string{fmt.Sprintf("You may play %d additional lands on each of your turns.", n)}
	}
	return nil
}

func conditionalLandPlayRows(v reflect.Value) []string {
	cp, _ := v.Interface().(ConditionalLandPlays)
	switch {
	case cp.EachPlayer && cp.Plays == 1:
		return []string{"Each player may play an additional land on each of their turns."}
	case cp.EachPlayer && cp.Plays > 1:
		return []string{fmt.Sprintf("Each player may play %d additional lands on each of their turns.", cp.Plays)}
	case cp.AtCharge > 0 && cp.Plays == 1:
		return []string{fmt.Sprintf("%d+ | You may play an additional land on each of your turns.", cp.AtCharge)}
	case cp.AtCharge > 0 && cp.Plays > 1:
		return []string{fmt.Sprintf("%d+ | You may play %d additional lands on each of your turns.", cp.AtCharge, cp.Plays)}
	case cp.AtLevel > 0 && cp.Plays == 1:
		return []string{"You may play an additional land on each of your turns."}
	case cp.AtLevel > 0 && cp.Plays > 1:
		return []string{fmt.Sprintf("You may play %d additional lands on each of your turns.", cp.Plays)}
	case cp.Plays == 1:
		return []string{fmt.Sprintf("As long as you control another %s, you may play an additional land on each of your turns.", cp.Another)}
	case cp.Plays > 1:
		return []string{fmt.Sprintf("As long as you control another %s, you may play %d additional lands on each of your turns.", cp.Another, cp.Plays)}
	}
	return nil
}

func libraryTopRows(v reflect.Value) []string {
	switch vis, _ := v.Interface().(LibraryTopVisibility); vis {
	case LibraryTopOwner:
		return []string{"You may look at the top card of your library any time."}
	case LibraryTopRevealed:
		return []string{"Play with the top card of your library revealed."}
	case LibraryTopRevealedEachPlayer:
		return []string{"Players play with the top card of their libraries revealed."}
	case LibraryTopOwnerEachPlayer:
		return []string{"Players may look at the top card of their library at any time."}
	}
	return nil
}

func handsRevealedRows(v reflect.Value) []string {
	switch scope, _ := v.Interface().(HandRevealScope); scope {
	case HandRevealOpponents:
		return []string{"Your opponents play with their hands revealed."}
	case HandRevealEachPlayer:
		return []string{"Players play with their hands revealed."}
	case HandRevealYou:
		return []string{"Play with your hand revealed."}
	}
	return nil
}

// opponentCommanderDamageMultiplierRows is Triple Threat's static (S8-15).
func opponentCommanderDamageMultiplierRows(v reflect.Value) []string {
	if v.Kind() == reflect.Int && v.Int() > 1 {
		return []string{fmt.Sprintf("Opponents receive %d times the commander damage they would be dealt.", v.Int())}
	}
	return nil
}

// powerPerShorterCreatureRows is The Judge of Height's static (S9-21).
func powerPerShorterCreatureRows(v reflect.Value) []string {
	if v.Kind() == reflect.Int && v.Int() > 0 {
		return []string{fmt.Sprintf("This creature gets +%d/+0 for each creature on the battlefield that it's taller than. (A creature's height is equal to its toughness plus its mana value.)", v.Int())}
	}
	return nil
}

// chosenPlayerCommanderLimitRows is Spice Rack's static (S8-15).
func chosenPlayerCommanderLimitRows(v reflect.Value) []string {
	if v.Kind() == reflect.Int && v.Int() > 0 {
		return []string{fmt.Sprintf("The chosen player's maximum commander size is %d.", v.Int())}
	}
	return nil
}

// revealsChosenPlayersDrawsRows is Booby Trap's static (#6238).
func revealsChosenPlayersDrawsRows(v reflect.Value) []string {
	if on, _ := v.Interface().(bool); on {
		return []string{"The chosen player reveals each card they draw."}
	}
	return nil
}

// revealsEveryPlayersDrawsRows is Sea of Sand's static (S8-32).
func revealsEveryPlayersDrawsRows(v reflect.Value) []string {
	if on, _ := v.Interface().(bool); on {
		return []string{"Players reveal each card they draw."}
	}
	return nil
}

// abilityRowNames is every name a row's label may begin with: the
// object's name now (a copy's is the copied card's), its printed name,
// and each face's.
func abilityRowNames(c *Card) []string {
	names := make([]string, 0, len(c.Faces))
	add := func(n string) {
		if n == "" {
			return
		}
		names = append(names, n)
		// A split card's catalog keys name a half ("Fire // Ice").
		if strings.Contains(n, " // ") {
			names = append(names, strings.Split(n, " // ")...)
		}
	}
	if c.effective != nil {
		add(c.effective.Name)
	}
	add(c.Name)
	for _, f := range c.Faces {
		add(f.Name)
	}
	return names
}

// abilityRowLabelSeparators are the ways a catalog label joins the
// card's name to what the row does.
var abilityRowLabelSeparators = []string{" — ", ": ", " - "}

// abilityRowLabel is raw with the object's own name dropped from the
// front, capitalised, or fallback when nothing is left.
func abilityRowLabel(raw string, names []string, fallback string) string {
	l, _ := abilityRowText(raw, names, fallback)
	return l
}

// abilityRowText is abilityRowLabel plus whether the fallback answered.
func abilityRowText(raw string, names []string, fallback string) (string, bool) {
	l := stripLeadingName(strings.TrimSpace(raw), names)
	if l == "" {
		return fallback, true
	}
	r, size := utf8.DecodeRuneInString(l)
	if unicode.IsLower(r) {
		return string(unicode.ToUpper(r)) + l[size:], false
	}
	return l, false
}

func stripLeadingName(l string, names []string) string {
	// A cast permission's label ends in the card it belongs to, "Play a
	// land from your graveyard (Crucible of Worlds)": the name is the
	// attribution a log wants and a tile already shows.
	for _, n := range names {
		if suffix := " (" + n + ")"; strings.HasSuffix(l, suffix) {
			l = strings.TrimSpace(strings.TrimSuffix(l, suffix))
			break
		}
	}
	for _, n := range names {
		if l == n {
			return ""
		}
		for _, sep := range abilityRowLabelSeparators {
			if strings.HasPrefix(l, n+sep) {
				return strings.TrimSpace(l[len(n)+len(sep):])
			}
		}
	}
	return l
}

// activatedKeywordAbilities are the CR 702 keyword abilities that are
// activated abilities whose whole effect the keyword defines. A row
// whose label starts with one of them is that keyword (cycling and its
// typecycling forms are matched by suffix, below).
var activatedKeywordAbilities = []string{
	"equip", "crew", "station", "unearth", "ninjutsu", "commander ninjutsu",
	"embalm", "eternalize", "scavenge", "transmute", "transfigure",
	"reconfigure", "outlast", "level up", "fortify", "reinforce", "encore",
	"saddle", "craft",
}

// IsKeywordActivatedAbility reports whether an activated row is a
// keyword ability whose effect the keyword defines — equip, crew,
// cycling and the rest of activatedKeywordAbilities — read off the
// row's Equip and Cycling bits and the head of its label (the words
// before the cost). An ability word ("Channel — …") or a keyword frame
// around the card's own effect ("Exhaust — {4}: Earthbend 4") is not
// one.
func IsKeywordActivatedAbility(a ActivatedAbilityShape) bool {
	if a.Equip || a.Cycling || a.Reconfigure {
		return true
	}
	head := strings.ToLower(a.Label)
	if i := strings.IndexAny(head, "{(:—"); i >= 0 {
		head = head[:i]
	}
	head = strings.TrimSpace(head)
	if head == "" {
		return false
	}
	if strings.HasSuffix(head, "cycling") {
		return true
	}
	for _, kw := range activatedKeywordAbilities {
		if head == kw || strings.HasPrefix(head, kw+" ") {
			return true
		}
	}
	return false
}

// sacrificeOutletRow reports whether an activated ability's whole cost
// is "Sacrifice a creature" or "Sacrifice another creature", perhaps
// with a life payment, and nothing limits how often or where it is
// activated (AbilityRow.SacrificeOutlet, #6610).
func sacrificeOutletRow(a ActivatedAbilityShape) bool {
	so := a.Cost.SacrificeOther
	if so == nil || (so.Label != "a creature" && so.Label != "another creature") {
		return false
	}
	if a.Condition != nil || a.OnlyOnce || a.AnyPlayer || a.ActiveWhen != (Designation{}) || a.Exhaust || a.Boast {
		return false
	}
	for _, z := range a.Zones {
		if z != ZoneBattlefield {
			return false
		}
	}
	rest := a.Cost
	rest.SacrificeOther, rest.Life = nil, 0
	return reflect.ValueOf(rest).IsZero()
}

// TriggeredKeyPurpose is the declared Purpose of c's triggered ability
// whose Key is `key`, a triggered StackItem's Label as it was put on the
// stack, and whether c has one (#6999: smart auto-pass reads whether the
// seat's own trigger on top copies its other abilities). Unlike an
// AbilityRow's Label, the Key keeps the card's name.
func TriggeredKeyPurpose(c *Card, key string) (Purpose, bool) {
	if c == nil || key == "" {
		return Purpose{}, false
	}
	for _, t := range triggersOf(c) {
		if t.Key == key {
			return t.Purpose, true
		}
	}
	return Purpose{}, false
}

// TriggeredKeyKeyword is the Keyword of c's triggered ability whose Key is
// `key` (a triggered StackItem's Label), "" when it has none or c has no
// such trigger (#7052: smart auto-pass reads whether the seat's own
// trigger on top is a keyword upkeep trigger that sacrifices its source).
func TriggeredKeyKeyword(c *Card, key string) string {
	if c == nil || key == "" {
		return ""
	}
	for _, t := range triggersOf(c) {
		if t.Key == key {
			return t.Keyword
		}
	}
	return ""
}
