package game

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// scoped_effects_test.go pins ADR 0041 phase 3's data record (#1497):
// every mod kind does what its constructor says in the layer it
// names, a record is a restore point, and a restore point naming an
// effect key this binary cannot interpret is refused rather than
// guessed at.

// scopedEffectChar recomputes and returns the card's post-layer
// characteristic.
func scopedEffectChar(t *testing.T, g *Game, id uuid.UUID) Characteristic {
	t.Helper()
	var out Characteristic
	found := false
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		if c, ok := g.battlefieldCardLocked(id); ok {
			out, found = c.Effective(), true
		}
	})
	if !found {
		t.Fatalf("card %s not on battlefield", id)
	}
	return out
}

func registerScopedEffectForTest(t *testing.T, g *Game, id uuid.UUID, mods []Mod, d Duration) {
	t.Helper()
	ok := false
	g.WithWriteLock(func() {
		ok = g.RegisterScopedEffectForEffect(uuid.Nil, g.PinnedObjectsLocked(id), mods, d, "test")
	})
	if !ok {
		t.Fatal("RegisterScopedEffectForEffect registered nothing")
	}
}

func TestEveryModKindAppliesInItsLayer(t *testing.T) {
	cases := []struct {
		name  string
		mods  []Mod
		check func(t *testing.T, before, after Characteristic, g *Game)
	}{
		{"setController", nil, nil}, // filled in below: needs a player ID
		{"addTypes", []Mod{AddTypesMod("Artifact")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if !typeListHas(c.Types, "Artifact") || !typeListHas(c.Types, "Creature") {
				t.Errorf("types = %v, want Artifact added to Creature", c.Types)
			}
		}},
		{"removeTypes", []Mod{RemoveTypesMod("Creature")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if typeListHas(c.Types, "Creature") {
				t.Errorf("types = %v, want Creature removed", c.Types)
			}
		}},
		{"addSubtypes", []Mod{AddSubtypesMod("Orc")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if !typeListHas(c.Subtypes, "Orc") || !typeListHas(c.Subtypes, "Bear") {
				t.Errorf("subtypes = %v, want Orc added to Bear", c.Subtypes)
			}
		}},
		// ADR 0109 §1: CR 305.7 on the Bear, which keeps its creature
		// type and loses its abilities (land_types_test.go has the land).
		{"setBasicLandTypes", []Mod{AddKeywordsMod("trample"), SetBasicLandTypesMod("Forest")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if !reflect.DeepEqual(c.Subtypes, []string{"Bear", "Forest"}) {
				t.Errorf("subtypes = %v, want [Bear Forest]", c.Subtypes)
			}
			if !c.AbilitiesRemoved || !reflect.DeepEqual(c.Abilities, []string{"trample"}) {
				t.Errorf("abilities = %v (removed %v), want the layer-6 trample over a layer-4 removal", c.Abilities, c.AbilitiesRemoved)
			}
		}},
		// ADR 0109 §2: "loses all land types" takes the Forest a layer-4
		// add gave the Bear, keeps its creature type, and takes no
		// ability (land_types_test.go has the land).
		{"loseLandTypes", []Mod{AddSubtypesMod("Forest"), AddKeywordsMod("trample"), LoseLandTypesMod()}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if !reflect.DeepEqual(c.Subtypes, []string{"Bear"}) {
				t.Errorf("subtypes = %v, want [Bear]", c.Subtypes)
			}
			if c.AbilitiesRemoved || !reflect.DeepEqual(c.Abilities, []string{"trample"}) {
				t.Errorf("abilities = %v (removed %v), want trample and no removal", c.Abilities, c.AbilitiesRemoved)
			}
		}},
		{"allCreatureTypes", []Mod{AllCreatureTypesMod()}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if !c.AllCreatureTypes {
				t.Error("AllCreatureTypes is not set")
			}
		}},
		{"setColors", []Mod{SetColorsMod("U")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if !reflect.DeepEqual(c.Colors, []string{"U"}) {
				t.Errorf("colors = %v, want [U]", c.Colors)
			}
		}},
		{"addColors", []Mod{AddColorsMod("B", "B")}, func(t *testing.T, base, c Characteristic, _ *Game) {
			want := append(append([]string(nil), base.Colors...), "B")
			if !reflect.DeepEqual(c.Colors, want) {
				t.Errorf("colors = %v, want %v (the base colours kept, black once)", c.Colors, want)
			}
		}},
		{"addKeywords", []Mod{AddKeywordsMod("flying", "flying")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			n := 0
			for _, a := range c.Abilities {
				if a == "flying" {
					n++
				}
			}
			if n != 1 {
				t.Errorf("abilities = %v, want flying exactly once", c.Abilities)
			}
		}},
		{"removeKeywords", []Mod{AddKeywordsMod("hexproof"), RemoveKeywordsMod("hexproof")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			for _, a := range c.Abilities {
				if a == "hexproof" {
					t.Errorf("abilities = %v, want hexproof removed", c.Abilities)
				}
			}
		}},
		{"loseAllAbilities", []Mod{AddKeywordsMod("trample"), LoseAllAbilitiesMod("defender")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if !reflect.DeepEqual(c.Abilities, []string{"defender"}) {
				t.Errorf("abilities = %v, want only the kept defender", c.Abilities)
			}
			if !c.AbilitiesRemoved {
				t.Error("AbilitiesRemoved is not stamped")
			}
		}},
		{"loseAllAbilitiesExceptMana", []Mod{AddKeywordsMod("trample"), LoseAllAbilitiesExceptManaMod()}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if len(c.Abilities) != 0 {
				t.Errorf("abilities = %v, want none", c.Abilities)
			}
			if !c.AbilitiesRemoved || !c.ManaAbilitiesKept {
				t.Errorf("AbilitiesRemoved %v, ManaAbilitiesKept %v; want both", c.AbilitiesRemoved, c.ManaAbilitiesKept)
			}
		}},
		{"addRestrictions", []Mod{AddRestrictionsMod(CantBlock)}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if c.Restrictions&CantBlock == 0 {
				t.Errorf("restrictions = %v, want CantBlock", c.Restrictions)
			}
		}},
		{"setBasePT", SetBasePTMods(0, 5), func(t *testing.T, _, c Characteristic, _ *Game) {
			if c.Power != 0 || c.Toughness != 5 {
				t.Errorf("P/T = %d/%d, want 0/5", c.Power, c.Toughness)
			}
		}},
		{"modifyPT", []Mod{ModifyPTMod(3, -1)}, func(t *testing.T, b, c Characteristic, _ *Game) {
			if c.Power != b.Power+3 || c.Toughness != b.Toughness-1 {
				t.Errorf("P/T = %d/%d, want %d/%d", c.Power, c.Toughness, b.Power+3, b.Toughness-1)
			}
		}},
		// #3996: CR 613.4d, after the 7c pump.
		{"switchPT", []Mod{ModifyPTMod(3, 0), SwitchPTMod()}, func(t *testing.T, b, c Characteristic, _ *Game) {
			if c.Power != b.Toughness || c.Toughness != b.Power+3 || !c.PTSwitched {
				t.Errorf("P/T = %d/%d switched %v, want %d/%d switched", c.Power, c.Toughness, c.PTSwitched, b.Toughness, b.Power+3)
			}
		}},
		// S8-32: a 1/1 lock over a pump and a switch (pt_lock.go).
		{"lockPT", []Mod{LockPTMod(1, 1), ModifyPTMod(3, 0), SwitchPTMod()}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if c.Power != 1 || c.Toughness != 1 || !c.PTLocked || c.PTSwitched {
				t.Errorf("P/T = %d/%d locked %v switched %v, want 1/1 locked and not switched", c.Power, c.Toughness, c.PTLocked, c.PTSwitched)
			}
		}},
		// #1571: one requirement per mod, attributed to the source.
		{"addAttackRequirement", []Mod{AddAttackRequirementMod(uuid.Nil), AddAttackRequirementMod(attackRequirementTestPlayer)}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if len(c.AttackRequirements) != 2 || c.AttackRequirements[0].OtherThan != uuid.Nil ||
				c.AttackRequirements[1].OtherThan != attackRequirementTestPlayer {
				t.Errorf("attack requirements = %+v, want a plain one and one naming the player", c.AttackRequirements)
			}
		}},
		// #2733: goad's CR 701.15b pair, with the goader on both, so the
		// creature reads as goaded.
		{"goad", []Mod{GoadMod(attackRequirementTestPlayer)}, func(t *testing.T, _, c Characteristic, _ *Game) {
			p := attackRequirementTestPlayer
			if len(c.AttackRequirements) != 2 || c.AttackRequirements[0].GoadedBy != p || c.AttackRequirements[0].OtherThan != uuid.Nil ||
				c.AttackRequirements[1].GoadedBy != p || c.AttackRequirements[1].OtherThan != p {
				t.Errorf("attack requirements = %+v, want goad's pair for the goader", c.AttackRequirements)
			}
		}},
		// #1651: "can't have" beats even a grant in the same record, and
		// is recorded for the strip.
		{"cantHaveKeywords", []Mod{CantHaveKeywordsMod("hexproof"), AddKeywordsMod("hexproof")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			for _, a := range c.Abilities {
				if a == "hexproof" {
					t.Errorf("abilities = %v, want hexproof stripped", c.Abilities)
				}
			}
			if !reflect.DeepEqual(c.CantHave, []string{"hexproof"}) {
				t.Errorf("CantHave = %v, want [hexproof]", c.CantHave)
			}
		}},
		// #1597: one block requirement per mod, of the kind it names.
		{"addBlockRequirement", []Mod{AddBlockRequirementMod(BlockRequirementMustBeBlocked), AddBlockRequirementMod(BlockRequirementLure)}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if len(c.BlockRequirements) != 2 || c.BlockRequirements[0].Kind != BlockRequirementMustBeBlocked ||
				c.BlockRequirements[1].Kind != BlockRequirementLure {
				t.Errorf("block requirements = %+v, want must-be-blocked then lure", c.BlockRequirements)
			}
		}},
		// #1715: capacity from a resolving effect, onto the fields the
		// statics write.
		{"addBlockCapacity", []Mod{AddBlockCapacityMod(2)}, func(t *testing.T, b, c Characteristic, _ *Game) {
			if c.AdditionalBlocks != b.AdditionalBlocks+2 {
				t.Errorf("AdditionalBlocks = %d, want %d", c.AdditionalBlocks, b.AdditionalBlocks+2)
			}
		}},
		{"blockAnyNumber", []Mod{BlockAnyNumberMod()}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if !c.BlocksAnyNumber {
				t.Error("BlocksAnyNumber is not set")
			}
		}},
		// #1879: Veiled Serpent's granted restriction, the printed
		// static's data.
		{"cantAttackUnlessDefenderControls", []Mod{CantAttackUnlessDefenderControlsMod(PermanentQuery{Subtypes: []string{"Island"}})}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if len(c.AttackTargetRestrictions) != 1 ||
				!samePermanentQueries(c.AttackTargetRestrictions[0].DefenderMustControl, islandQuery) {
				t.Errorf("attack-target restrictions = %+v, want one asking for an Island", c.AttackTargetRestrictions)
			}
		}},
		// #2562: CR 612.8, the bear has only the new name.
		{"setName", []Mod{SetNameMod("Everflame, Heroes' Legacy")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if c.Name != "Everflame, Heroes' Legacy" {
				t.Errorf("name = %q, want Everflame, Heroes' Legacy", c.Name)
			}
		}},
		// S82 gap7 f179 (Fear of Forgetting Names): CR 612.8, the bear has no name.
		{"loseName", []Mod{LoseNameMod()}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if c.Name != "" {
				t.Errorf("name = %q, want none", c.Name)
			}
		}},
		// #2562: CR 205.1a, a set: the Creature type goes, and with it
		// the Bear (its creature type); the supertype is gained.
		{"setTypes", []Mod{SetTypesMod([]string{"Artifact"}, []string{"Equipment"}, "Legendary")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if !reflect.DeepEqual(c.Types, []string{"Artifact"}) || !reflect.DeepEqual(c.Subtypes, []string{"Equipment"}) ||
				!typeListHas(c.Supertypes, "Legendary") {
				t.Errorf("type line = %v %v — %v, want Legendary Artifact — Equipment", c.Supertypes, c.Types, c.Subtypes)
			}
		}},
		// CR 205.4b: the supertype is gained and the type line stays.
		{"addSupertypes", []Mod{AddSupertypesMod("Legendary")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if !reflect.DeepEqual(c.Types, []string{"Creature"}) || !reflect.DeepEqual(c.Subtypes, []string{"Bear"}) ||
				!typeListHas(c.Supertypes, "Legendary") {
				t.Errorf("type line = %v %v — %v, want Legendary Creature — Bear", c.Supertypes, c.Types, c.Subtypes)
			}
		}},
		// #2144: CR 205.1a for the creature types alone: the Bear goes,
		// the Frog comes, and the card types stay.
		{"setCreatureTypes", []Mod{SetCreatureTypesMod("Frog")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if !reflect.DeepEqual(c.Types, []string{"Creature"}) || !reflect.DeepEqual(c.Subtypes, []string{"Frog"}) {
				t.Errorf("type line = %v — %v, want Creature — Frog", c.Types, c.Subtypes)
			}
		}},
		// #4072: the Human goes, the type line is otherwise kept.
		{"loseSubtypes", []Mod{AddSubtypesMod("Human"), LoseSubtypesMod("human")}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if typeListHas(c.Subtypes, "Human") || !reflect.DeepEqual(c.Types, []string{"Creature"}) {
				t.Errorf("type line = %v — %v, want Creature with no Human", c.Types, c.Subtypes)
			}
		}},
		// #4691: the Bear goes and nothing comes; the card type stays.
		{"loseAllCreatureTypes", []Mod{LoseAllCreatureTypesMod()}, func(t *testing.T, _, c Characteristic, _ *Game) {
			if len(c.Subtypes) != 0 || c.AllCreatureTypes || !reflect.DeepEqual(c.Types, []string{"Creature"}) {
				t.Errorf("type line = %v — %v (all %v), want Creature with no creature type", c.Types, c.Subtypes, c.AllCreatureTypes)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newActiveGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			id := pushScopedTestCreature(g, me.ID, 2, 2)
			mods, check := tc.mods, tc.check
			if tc.name == "setController" {
				mods = []Mod{SetControllerMod(opp.ID)}
				check = func(t *testing.T, _, c Characteristic, _ *Game) {
					if c.Controller != opp.ID {
						t.Errorf("controller = %s, want %s", c.Controller, opp.ID)
					}
				}
			}
			before := scopedEffectChar(t, g, id)
			registerScopedEffectForTest(t, g, id, mods, IndefiniteDuration())
			check(t, before, scopedEffectChar(t, g, id), g)
		})
	}
}

// attackRequirementTestPlayer is the "other than" player the
// addAttackRequirement case names — any ID will do, the mod only
// carries it.
var attackRequirementTestPlayer = uuid.MustParse("00000000-0000-0000-0000-000000001571")

// TestEveryModKindHasATestCase keeps the table above honest: a kind
// added to the vocabulary without a case is a kind nothing checks.
func TestEveryModKindHasATestCase(t *testing.T) {
	covered := map[ModKind]bool{
		ModSetController: true, ModAddTypes: true, ModRemoveTypes: true, ModAddSubtypes: true,
		ModAllCreatureTypes: true, ModSetColors: true, ModAddColors: true, ModAddKeywords: true, ModRemoveKeywords: true,
		ModLoseAllAbilities: true, ModLoseAllAbilitiesExceptMana: true, ModLoseOwnAbility: true, ModAddRestrictions: true, ModSetBasePower: true,
		ModSetBaseToughness: true, ModModifyPT: true, ModSwitchPT: true, ModLockPT: true, ModAddAttackRequirement: true, ModAttackPlayerIfAble: true, ModAttackPermanentIfAble: true, ModGoad: true,
		ModAddBlockRequirement: true, ModAddBlockCapacity: true, ModBlockAnyNumber: true,
		ModCantAttackUnlessDefenderControls: true,
		ModCantAttackPlayer:                 true, // #3400: cases in cards/effects/promise_of_loyalty_test.go
		ModCantAttackOwner:                  true, // ADR 0180: cases in cant_attack_owner_mod_test.go
		ModWaiveDefender:                    true, // #1936: cases in defender_waivers_test.go
		ModDamageByToughness:                true, // #5368: cases in cards/effects/cmdr_b23_test.go
		ModSetBasicLandTypes:                true,
		ModLoseLandTypes:                    true,
		// ADR 0093 PR 4 (#1584): its cases are in scoped_grants_test.go,
		// because a grant needs a catalog bundle to mean anything.
		ModGrantAbilities: true,
		// ADR 0155 Decision 9 (#3202): its cases are in
		// borrowed_abilities_resolved_test.go, because a lent row needs a
		// catalog row to mean anything.
		ModBorrowAbilities: true,
		// ADR 0041 P8 (tier 3b): replacement kinds, which no layer
		// applies. Their cases are in scoped_replacements_test.go here
		// and in cards/effects.
		ModPreventCombatDamage: true, ModPreventDamage: true,
		ModExileInsteadOfLeaving: true, ModExileInsteadOfGraveyard: true,
		// ADR 0041 P8 (tier 3b-2, #1497): block-rule kinds, which no
		// layer applies either. Their cases are in
		// scoped_block_rules_test.go here and in cards/effects.
		ModCantBeBlockedExceptBy: true, ModLimitBlockersPerDefender: true,
		ModCantBeBlockedByPlayer: true, ModCantBlockPlayersCreatures: true, ModCantBeBlockedByPower: true, ModCantBeBlockedByColor: true,
		ModCantBeBlockedBySubtypes:     true, // #4100
		ModCantBlockSubtypes:           true, // Pyrophobia, cases in cards/effects
		ModCantBeBlockedByPowerAtLeast: true, // Squeak By, cases in scoped_block_rules_test.go
		ModCantBeBlockedByTokens:       true, // Legion Loyalist, cases in scoped_block_rules_tokens_test.go
		ModCantBeBlockedByObject:       true, // #4307, cases in scoped_block_rules_object_test.go
		ModCantBeBlockedByMoreThan:     true, // cases in scoped_block_rules_max_test.go
		ModSchemesCantBeSetInMotion:    true, // GAP7 f218 (All in Good Time), cases in cards/effects/tests/s82v/schemes_gap7_f218_test.go
		// #1651: cantHaveKeywords has a case above; waiveHexproof is read
		// by targeting, not a layer, and its cases are in
		// cant_have_1651_test.go here and in cards/effects.
		ModCantHaveKeywords: true, ModWaiveHexproof: true,
		// #5635: read by targeting; cases in shroud_waiver_test.go.
		ModWaiveShroud: true,
		// #5948: Shay Cormac's "lose protection and ward". Its cases are in
		// lose_keyword_families_test.go here and in cards/effects.
		ModRemoveKeywordPrefixes: true, ModSuppressWard: true,
		// #5948: Tax Collector's timed cost increase, read by the cast
		// pricer. Its cases are in scoped_cost_tax_test.go here and in
		// cards/effects.
		ModSpellsCostMoreForOpponents: true,
		// #5514: noncreature-only twin; cases in scoped_cost_tax_test.go.
		ModNoncreatureSpellsCostMoreForOpponents: true,
		// S82 gap8 g003: the every-caster twin; cases in cards/effects.
		ModNoncreatureSpellsCostMore: true,
		// S82 gap8 g003: one draw from the bottom; cases in draw_from_bottom_once_test.go.
		ModDrawNextFromBottom: true,
		// #6093: the timed reduction, read by the cast pricer too. Its
		// cases are in scoped_cost_reduction_test.go here and in
		// cards/effects.
		ModSpellsCostLessForPlayer: true, ModExiledSpellsCostLessForPlayer: true,
		// Gap7 f030: Shellfish Scholar's from-graveyard twin; cases in
		// cards/effects (s82_old_f030_test.go).
		ModGraveyardSpellsCostLessForPlayer: true,
		// S82 batch 206: Cheering Fanatic's named reduction; cases in
		// scoped_cost_reduction_test.go and cards/effects.
		ModNamedSpellsCostLess: true,
		// S82 GAP7 f118: a card's own perpetual cost change, read by the cast pricer;
		// its cases are in perpetual_cost_test.go.
		ModPerpetualCostLess: true, ModPerpetualCostMore: true,
		// S82 GAP8 S8-01: a card's own perpetual mana cost, read through
		// Card.CurrentManaCost; its cases are in perpetual_mana_cost_test.go.
		ModSetManaCost: true, ModIncorporate: true,
		// S8-31: Prophet of the Planeswalker's perpetual loyalty-cost addition, read by
		// LoyaltyAdjustedCostForEffect; cases in perpetual_loyalty_cost_test.go.
		ModPerpetualLoyaltyCostAdd: true,
		// S82 #5473: The Dining Car's activation reduction; cases in
		// cards/effects (planes_seam5_d_dining_car_test.go).
		ModArtifactTokenAbilitiesCostLess: true,
		// #3860: read by targeting, like the waiver. Its cases are in
		// targeting_bar_test.go.
		ModCantBeTargetedByOpponents: true,
		// #5718: Peace Talks' table-wide bar, read by targeting too. Its
		// cases are in targeting_bar_table_test.go.
		ModCantBeTargetedBySpellsOrActivated: true,
		// #6263: Autumn's Veil's colour bar, read by targeting too. Its
		// cases are in cant_be_countered_by_color_test.go.
		ModCantBeTargetedBySpellsOfColors: true,
		// S82 old b333: Display of Dominance's opponents-only variant, same
		// reader; its cases are in cant_be_countered_by_color_test.go.
		ModCantBeTargetedByOpponentSpellsOfColors: true,
		// #1593: becomeCopy is layer 1, materialised onto the printed
		// baseline before the pass rather than applied in it. Its cases
		// are in duration_copy_test.go here and in cards/effects.
		ModBecomeCopy: true,
		// ADR 0160: textBox is layer 3, materialised onto the key before
		// the pass. Its cases are in text_box_test.go here and in
		// cards/effects.
		ModExchangeText: true,
		// ADR 0160's 2026-10-15 amendment: changeText is layer 3 too,
		// materialised onto Card.TextWords before the pass. Its cases are
		// in text_words_test.go here and in cards/effects.
		ModChangeText: true,
		// ADR 0107 §5: rules gates and Flames of the Blood Hand's life
		// replacement, read by no layer. Their cases are in
		// unpreventable_damage_test.go and cant_gain_life_test.go.
		ModDamageCantBePrevented: true, ModDamageCantBeRedirected: true,
		ModCantGainLife: true, ModGainNoLife: true,
		// Everybody Lives!: the loss twin of "can't gain life", read by the
		// life gate, the damage tail and the pay-life check. Its cases are
		// in the effects package's S82 GAP batch 95 tests.
		ModCantLoseLife: true,
		// #4307: Squid Fire Knight's dice replacement, read by no layer.
		// Its cases are in dice_roll_test.go and cards/effects.
		ModRollExtraDieIgnoreOne: true,
		// #5875: Urabrask, Heretic Praetor's next-draw replacement, read
		// by no layer. Its cases are in next_draw_exile_top_test.go and
		// cards/effects.
		ModNextDrawExileTopPlay: true,
		// #5641: Aladdin's Lamp's and Ring of Ma'rûf's next-draw replacement,
		// read by no layer. Its cases are in next_draw_instead_test.go.
		ModNextDrawInstead: true,
		// #5612: Plagiarize's draws-go-to-its-controller replacement, read
		// by no layer. Its cases are in scoped_draws_to_controller_test.go.
		ModDrawsGoToController: true,
		// S10-18: Syr Acha's turn-long draw doubling, read by no layer. Its
		// cases are in scoped_draws_doubled_test.go and cards/effects.
		ModDrawsDoubled: true,
		// S82: Mangara's Tome's next-draw replacement from its linked
		// pile, read by no layer. Its cases are in draw_modified_test.go
		// and cards/effects.
		ModNextDrawFromLinkedPile: true,
		// #4973: Brad Boimler's extra counter, read by no layer. Its cases
		// are in one_more_counter_test.go and cards/effects.
		ModOneMoreCounter: true,
		// #5235: Prairie Dog's extra +1/+1 counter, read by no layer. Its
		// cases are in one_more_counter_test.go and cards/effects.
		ModOneMorePlusOneCounter: true,
		// #5368: Kaya, Geist Hunter's token doubling, read by no layer. Its
		// cases are in multiply_tokens_test.go and cards/effects.
		ModMultiplyTokens: true,
		// Crafty Cutpurse's token redirect, read by no layer. Its cases
		// are in redirect_tokens_test.go and cards/effects.
		ModRedirectTokens: true,
		// #5251: Lumbering Laundry's look at face-down creatures, read by
		// no layer. Its cases are in face_down_look_test.go, in
		// protocol's face_down_look_view_test.go and in cards/effects.
		ModLookAtFaceDownCreatures: true,
		// ADR 0107 §6: the next-damage shield is a replacement. Its
		// cases are in prevent_next_from_source_test.go.
		ModPreventNextFromSource: true,
		// ADR 0108 §7: the not-one-use shield is a replacement. Its
		// cases are in prevent_from_source_test.go and
		// divide_shield_test.go.
		ModPreventFromSource: true,
		// ADR 0108 §1 and §2: a replacement and a rules gate. Their
		// cases are in exile_if_dies_test.go.
		ModExileIfWouldDie: true, ModCantBeRegenerated: true,
		// Debt of Loyalty's regeneration rider. Its cases are in
		// regeneration_rider_test.go.
		ModRegenerationGainsControl: true,
		// ADR 0187 §4: a rules gate read in the combat damage pass. Its
		// cases are in assigns_no_combat_damage_test.go.
		ModAssignsNoCombatDamage: true,
		// #3275: a rules gate read by every sacrifice route. Its cases
		// are in cant_be_sacrificed_test.go.
		ModCantBeSacrificed: true,
		// #6201: a rules gate read by every phase-out. Its cases are in
		// phasing_extras_test.go.
		ModCantPhaseOut: true,
		// #6239: a one-shot rules gate read by the adapt. Its cases are
		// in the effects package's adapt test.
		ModAdaptIgnoresCounters: true,
		// #6200: Camouflage's rules gate, read by the declare-blockers
		// step. Its cases are in blocks_by_piles_test.go.
		ModBlocksByPiles: true,
		// ADR 0108 §4: Yawgmoth's Will's replacement. Its cases are in
		// scoped_exile_your_graveyard_test.go.
		ModExileInsteadOfYourGraveyard: true,
		// Yawgmoth's Testament's replacement. Its cases are in the effects
		// package's S82 gap7 batch f044 tests.
		ModBottomInsteadOfYourGraveyardOrExile: true,
		// Don't Blink: the entering-from-exile replacement. Its cases are
		// in the effects package's S82 GAP batch 94 tests.
		ModShuffleInsteadOfEnteringFromExile: true,
		// #6093: Cone of Cold's timed enters-tapped replacement. Its
		// cases are in scoped_enters_tapped_test.go.
		ModCreaturesEnterTappedForOpponents: true,
		// Mistcaller's timed exile-uncast replacement. Its cases are in
		// scoped_exile_uncast_test.go.
		ModExileUncastCreatures: true,
		// Hallowed Moonlight's timed exile-uncast replacement, tokens included.
		// Its cases are in scoped_exile_uncast_tokens_test.go.
		ModExileUncastCreaturesAndTokens: true,
		// #6260: Gather Specimens' entry-controller replacement. Its cases
		// are in scoped_enters_under_control_test.go.
		ModCreaturesEnterUnderYourControl: true,
		// #6160: Mystic Reflection's one-shot entry copy. Its cases are in
		// scoped_enter_as_copies_test.go.
		ModNextEntersAsCopies: true,
		// #6147: its "this turn" sibling over any permanents. Its cases
		// are in scoped_permanents_enter_tapped_test.go.
		ModPermanentsEnterTapped: true,
		// #5521: Combine Guildmage's replacement. Its cases are in
		// scoped_creatures_enter_with_counter_test.go.
		ModCreaturesEnterWithPlusOneCounter: true,
		// ADR 0108 §3: the damage multiplier is a replacement. Its cases
		// are in multiply_damage_test.go.
		ModMultiplyDamage: true,
		// #4468: the additive sibling. Its cases are in
		// add_damage_test.go.
		ModAddDamage: true,
		// S82: Equal Treatment's setting. Its cases are in
		// set_damage_test.go.
		ModSetDamage: true,
		// S82: Kill-Suit Cultist's one-shot replacement. Its cases are in
		// next_damage_instead_test.go.
		ModNextDamageInstead: true,
		// ADR 0108 §9: the redirection is a replacement. Its cases are in
		// redirect_damage_test.go.
		ModRedirectDamage: true,
		// ADR 0108 PR 2: the combat-only next-damage shield. Its cases
		// are in multiply_damage_test.go.
		ModPreventNextCombatFromSource: true,
		// ADR 0109 §4: the land-play gate. Its cases are in
		// land_play_gate_test.go.
		ModCantPlayLands: true, ModCantActivatePowerUp: true,
		// ADR 0066 amendment 2026-10-10 (#2559): the hand ban, read by
		// both gates. Its cases are in hand_play_ban_test.go.
		ModCantPlayFromHand: true,
		// S82: Firestorm Phoenix's one locked hand card, read by both
		// gates. Its cases are in hand_card_lock_test.go.
		ModHandCardLocked: true,
		// ADR 0066 amendment 2026-10-16 (#1987): the own-graveyard ban,
		// read by both gates. Its cases are in graveyard_play_ban_test.go.
		ModCantPlayFromOwnGraveyard: true,
		// S82 OLD batch 573: Conjurer's Ban's named land-play ban, read by
		// the land-play gate. Its cases are in the card's test
		// (tests/s82m/s82_old_b573_cards_test.go).
		ModCantPlayLandsNamed: true,
		// S8-20: Noyd's Food-token ban, read by the token creation. Its
		// cases are in wall_timer_end_test.go
		// (TestATokenSubtypeBanStopsOnlyThatPlayersTokens).
		ModPlayerCantCreateTokensOfSubtype: true,
		// ADR 0109 §4 amendment 2026-10-23 (#1986): an ignored static
		// ability, read by both gates. Its cases are in
		// ignore_effect_test.go.
		ModIgnoreEffect: true,
		// S82 (#5458): Guardian Angel's pay-{1} grant, read by the
		// pay_to_prevent special action. Its cases are in
		// pay_to_prevent_test.go.
		ModPayToPrevent: true,
		// ADR 0096 amendment (#2039): the monarch gate. Its cases are in
		// monarch_test.go and jared_carthalion_test.go.
		ModCantBecomeMonarch: true,
		// ADR 0032 amendment (#3515): the turn-limited legend-rule
		// exemption. Its cases are in legend_rule_this_turn_test.go.
		ModLegendRuleDoesntApply: true,
		// ADR 0216 slice 4 (#4870): the entry gate. Its cases are in
		// cards_cant_enter_from_exile_test.go and the effects package's
		// Bad Wolf Bay tests.
		ModCardsCantEnterFromExile: true,
		// ADR 0146 amendment (#2928): who casts each player's ballot.
		// Its cases are in council_vote_zone_chooser_test.go and
		// illusion_of_choice_test.go.
		ModVoteChooser: true,
		// #2562: cases above.
		ModSetName: true, ModSetTypes: true, ModAddSupertypes: true, ModLoseName: true,
		// #6199: cases in remove_supertypes_test.go.
		ModRemoveSupertypes: true,
		// #2144: case above.
		ModSetCreatureTypes: true,
		// #4072: case above and in lose_subtypes_test.go.
		ModLoseSubtypes: true,
		// #4691: case above and in lose_all_creature_types_test.go.
		ModLoseAllCreatureTypes: true,
		// "assign combat damage as though it weren't blocked" for a
		// duration: assigns_as_unblocked_mod_test.go.
		ModAssignsAsThoughUnblocked: true,
		// Outmaneuver: the mandatory sibling, same file.
		ModMustAssignAsThoughUnblocked: true,
		// #3398: the duration attack tax. Its cases are in
		// attack_tax_duration_test.go.
		ModAttackTax: true,
		// #5869: its life-priced sibling, same file.
		ModAttackTaxLife: true,
		// ADR 0188 Decision 1 (#3559): the skip-your-next-turn debt. Its
		// cases are in turn_skip_test.go.
		ModSkipTurns: true,
		// ADR 0188 Decision 3a (#3563): a step of one extra turn skipped.
		// Its cases are in turn_skip_step_test.go.
		ModSkipExtraTurnStep: true,
		// ADR 0058 amendment 2026-10-16 (#3995): a player-wide untap
		// skip. Its cases are in untap_player_skip_test.go.
		ModSkipNextUntapStep: true,
		// #5075 (Empty City Ruse): a player's next turn's combat phases
		// skipped. Its cases are in skip_combat_phases_test.go.
		ModSkipCombatPhases: true,
		// #5838 (Blinding Angel): a player's next combat phase skipped.
		// Its cases are in skip_next_combat_phase_test.go.
		ModSkipNextCombatPhase: true,
		// #6144 (Avizoa, Ivory Gargoyle): a player's next untap or draw
		// step skipped. Its cases are in skip_next_step_test.go.
		ModSkipNextStep: true,
		// #6218 (Undiscovered Paradise): a permanent returned to hand in
		// a player's next untap step. Its cases are in
		// untap_type_choice_test.go.
		ModReturnAtNextUntap: true,
		// #6226 (Fatespinner): a step or phase skipped this turn. Its
		// cases are in skip_this_turn_test.go.
		ModSkipThisTurn: true,
		// #6244 (Stunning Reversal): the next loss this turn replaced.
		// Its cases are in next_loss_replacement_test.go.
		ModNextLossInstead: true,
		// S82 OLD b385 (War Cadence): cases in block_tax_this_turn_test.go.
		ModBlockTaxThisTurn: true,
		// #1997: Hall of Gemstone's recolouring, a replacement. Its
		// cases are in land_mana_color_test.go.
		ModLandManaIsColor: true,
		// #6210: Harvest Mage's chosen colour; cases in
		// cards/effects/tests/m/mana_color_of_choice_test.go.
		ModLandManaOfChosenColor: true,
		// S82 OLD b679: Pale Moon's colourless nonbasic lands; cases in
		// land_mana_colorless_test.go.
		ModNonbasicLandManaColorless: true,
		// Chaos Moon (S82 OLD b834): cases in land_mana_colorless_test.go.
		ModLandSubtypeManaColorless: true,
		// Quarum Trench Gnomes (S82 OLD b866): cases in land_mana_white_colorless_test.go.
		ModLandManaWhiteToColorless: true,
		// Melira, the Living Cure: a rule gate on poison counters for one
		// player. Its cases are in cant_get_poison_test.go.
		ModCantGetPoisonCounters: true,
		// #6241: cases in cant_get_counters_test.go.
		ModPlayerCantGetCounters: true,
		// S82: Soul Echo's counter-spending damage replacement; cases in
		// budgeted_shields_test.go.
		ModDamageRemovesCounters: true,
		// S82: False Dawn's mana colour replacement and spend grant; cases
		// in mana_color_replacement_test.go.
		ModManaYouAddIsColor:    true,
		ModSpendColorAsAnyColor: true,
		// S82: Deep Water's land mana type replacement; cases in
		// land_mana_type_replacement_test.go.
		ModLandManaIsTypeForPlayer: true,
		// S82: Pyramids' one-shot destruction replacement; cases in
		// next_destroy_removes_damage_test.go.
		ModNextDestroyRemovesDamage: true,
		// S82: Johan's "attacking doesn't cause creatures you control to
		// tap"; cases in attacking_doesnt_tap_test.go.
		ModAttackingDoesntTap: true,
		// S11-06: Ood Sphere's "can't become tapped"; cases in
		// cant_become_tapped_test.go.
		ModCantBecomeTapped: true,
		// S82 ATQ (Titania's Song): a departed source's static rows; cases
		// in static_outlives_source_test.go.
		ModContinueStatic: true,
		// ADR 0216 slice 5 (GAP7 S7-01): Fixed Point in Time's and
		// Probability Flux's stored rules; cases in phenomena_test.go.
		ModPlanarDieWalkIsChaos:      true,
		ModEachRollExtraDieIgnoreOne: true,
		// S9-03: The Big Idea's summed d6, read by no layer; cases in
		// dice_three_test.go and cards/effects.
		ModRollTwoSummedNext: true,
	}
	for _, k := range ModKinds() {
		if !covered[k] {
			t.Errorf("mod kind %q has no case in TestEveryModKindAppliesInItsLayer", k)
		}
	}
}

func TestRegisteringAnUnknownModKindPanics(t *testing.T) {
	g := newActiveGame(t)
	id := pushScopedTestCreature(g, g.Seats[0].ID, 2, 2)
	defer func() {
		if recover() == nil {
			t.Error("an unknown mod kind registered without a panic")
		}
	}()
	g.WithWriteLock(func() {
		g.RegisterScopedEffectForEffect(uuid.Nil, g.PinnedObjectsLocked(id),
			[]Mod{{Kind: "notAKind"}}, IndefiniteDuration(), "test")
	})
}

// TestAScopedEffectIsARestorePoint is the point of the slice: a game
// holding only data-backed effects is a full restore point, and the
// restored game applies them.
func TestAScopedEffectIsARestorePoint(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := pushScopedTestCreature(g, me.ID, 2, 2)
	registerScopedEffectForTest(t, g, id, []Mod{ModifyPTMod(2, 2), AddSubtypesMod("Orc")}, IndefiniteDuration())

	snap := g.CaptureSnapshot()
	if !snap.Restorable() {
		t.Fatalf("a game holding only a scoped effect is not a restore point: %+v", snap.Continuations)
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	var decoded GameSnapshot
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	restored, err := decoded.RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	c := scopedEffectChar(t, restored, id)
	if c.Power != 4 || c.Toughness != 4 || !typeListHas(c.Subtypes, "Orc") {
		t.Errorf("restored: %d/%d subtypes %v, want 4/4 with Orc", c.Power, c.Toughness, c.Subtypes)
	}
}

// corruptAndRestore captures a game with one scoped effect, lets the
// caller damage the snapshot, and restores it both ways.
func corruptAndRestore(t *testing.T, corrupt func(s *GameSnapshot)) (error, error) {
	t.Helper()
	g := newActiveGame(t)
	id := pushScopedTestCreature(g, g.Seats[0].ID, 2, 2)
	registerScopedEffectForTest(t, g, id, []Mod{ModifyPTMod(1, 1)}, IndefiniteDuration())
	g.WithWriteLock(func() {
		g.DelayedTriggers = []*DelayedTrigger{{ID: uuid.New(), Controller: g.Seats[0].ID, At: StepEnd,
			Body: carriedTestBodyKey}}
	})
	snap := g.CaptureSnapshot()
	corrupt(snap)
	_, errLoose := snap.Restore()
	_, errStrict := snap.RestoreStrict()
	return errLoose, errStrict
}

// TestAnUnknownEffectKeyIsRefused is ADR 0041 P4's promise: a file
// naming a mod kind, or a tier-2 body or condition key, that this
// binary cannot interpret is the rollback case, and is refused with
// ErrUnknownEffectKey — by the loose restore and the strict one — not
// restored with the effect silently missing.
func TestAnUnknownEffectKeyIsRefused(t *testing.T) {
	cases := map[string]func(s *GameSnapshot){
		"mod kind": func(s *GameSnapshot) { s.ScopedEffects[0].Mods[0].Kind = "grantAbilitiesFromTheFuture" },
		"delayed-trigger body": func(s *GameSnapshot) {
			s.DelayedTriggers[0].Body = "nobody/registered-this-body"
		},
		"delayed-trigger condition": func(s *GameSnapshot) {
			s.DelayedTriggers[0].Condition = "nobody/registered-this-condition"
		},
		"stack-item body": func(s *GameSnapshot) {
			s.PendingTriggers = append(s.PendingTriggers, stackItemSnapshot{ID: uuid.New(), Body: "nobody/registered-this-body"})
		},
		// Tier 3b: a replacement mod's delayed-trigger body.
		"scoped-effect then body": func(s *GameSnapshot) {
			s.ScopedEffects[0].Mods[0].Then = "nobody/registered-this-body"
		},
		"scoped-effect scope": func(s *GameSnapshot) { s.ScopedEffects[0].Scope = "everythingFromTheFuture" },
	}
	for name, corrupt := range cases {
		t.Run(name, func(t *testing.T) {
			loose, strict := corruptAndRestore(t, corrupt)
			for which, err := range map[string]error{"Restore": loose, "RestoreStrict": strict} {
				if !errors.Is(err, ErrUnknownEffectKey) {
					t.Errorf("%s: err = %v, want ErrUnknownEffectKey", which, err)
				}
			}
		})
	}
	// And the uncorrupted file is fine.
	loose, strict := corruptAndRestore(t, func(*GameSnapshot) {})
	if loose != nil || strict != nil {
		t.Errorf("an intact file was refused: %v / %v", loose, strict)
	}
}

// TestScopedEffectIsPureData holds ADR 0041 P1's parameter rule: the
// record, and everything it holds, is bool, ints, strings, UUIDs and
// the engine's enums — no func, interface, pointer or map.
func TestScopedEffectIsPureData(t *testing.T) {
	var walk func(rt reflect.Type, path string)
	seen := map[reflect.Type]bool{}
	walk = func(rt reflect.Type, path string) {
		if seen[rt] {
			return
		}
		seen[rt] = true
		switch rt.Kind() {
		case reflect.Func, reflect.Interface, reflect.Pointer, reflect.Map, reflect.Chan, reflect.UnsafePointer:
			t.Errorf("%s is a %s; a ScopedEffect holds plain data only", path, rt.Kind())
		case reflect.Slice, reflect.Array:
			if rt == reflect.TypeOf(uuid.UUID{}) {
				return
			}
			walk(rt.Elem(), path+"[]")
		case reflect.Struct:
			for i := 0; i < rt.NumField(); i++ {
				f := rt.Field(i)
				if f.PkgPath != "" {
					t.Errorf("%s.%s is unexported and would not reach the snapshot", path, f.Name)
				}
				walk(f.Type, path+"."+f.Name)
			}
		}
	}
	walk(reflect.TypeOf(ScopedEffect{}), "ScopedEffect")
}

// TestAmassedArmyIsARestorePoint: before #1497 the Orc on a Zombie
// Army was a closure for the rest of the game, and the table had no
// restore point for as long as the Army lived.
func TestAmassedArmyIsARestorePoint(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	existing := seedArmy(g, me.ID, "Zombie")
	amass(t, g, me, "Orc", 1)

	snap := g.CaptureSnapshot()
	if !snap.Restorable() {
		t.Fatalf("an amassed Army is not a restore point: %+v", snap.Continuations)
	}
	restored, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	c := scopedEffectChar(t, restored, existing)
	if !typeListHas(c.Subtypes, "Orc") || !typeListHas(c.Subtypes, "Zombie") {
		t.Errorf("restored Army subtypes = %v, want Zombie and Orc", c.Subtypes)
	}
	for _, l := range snap.Continuations.Labels {
		if strings.Contains(l, "amass") {
			t.Errorf("census names amass: %q", l)
		}
	}
}

// TestAPinnedRecordSurvivesItsObjectPhasing: the pin is garbage
// collection for an object that is GONE, and a phased-out permanent is
// not gone (CR 702.26d). The record stops applying while the object is
// out — the layer pass cannot see it — and applies again when it
// phases in.
func TestAPinnedRecordSurvivesItsObjectPhasing(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me := g.Seats[0].ID
	bear := pushPhasingTestCard(g, me, "Grizzly Bears", "Creature — Bear")
	var d Duration
	g.WithWriteLock(func() { d = g.PinnedTo(IndefiniteDuration(), bear) })
	registerScopedEffectForTest(t, g, bear, []Mod{AddSubtypesMod("Orc")}, d)

	g.WithWriteLock(func() { _ = g.PhaseOutForEffect(uuid.Nil, bear) })
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked(); g.ClearExpiredScopedStaticsLocked() })
	if n := len(g.ScopedEffects); n != 1 {
		t.Fatalf("%d scoped effects after the phase-out, want 1 — phasing is not a zone change", n)
	}
	g.WithWriteLock(func() { g.performPhasingLocked(me) })
	if c := scopedEffectChar(t, g, bear); !typeListHas(c.Subtypes, "Orc") {
		t.Errorf("after phasing in: subtypes %v, want Orc", c.Subtypes)
	}
}

// TestAForAsLongAsDurationEndsWhenItsSourcePhasesOut is CR 702.26f,
// and the reason only the PIN looks in g.PhasedOut: a "for as long as
// ~ remains on the battlefield" duration tracks its source, and a
// phased-out source can no longer be seen, so the effect ends — a
// Sower of Temptation that phases out gives the creature back.
func TestAForAsLongAsDurationEndsWhenItsSourcePhasesOut(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	sower := pushPhasingTestCard(g, me, "Sower of Temptation", "Creature — Faerie Wizard")
	victim := pushPhasingTestCard(g, opp, "Grizzly Bears", "Creature — Bear")
	g.WithWriteLock(func() {
		d, ok := g.ForAsLongAsOnBattlefieldDuration(sower)
		if !ok {
			t.Fatal("setup: the Sower is not on the battlefield")
		}
		g.GainControlForEffect(sower, victim, me, d, "Sower of Temptation")
	})
	if got := controllerOfCard(t, g, victim); got != me {
		t.Fatalf("setup: controller %s, want %s", got, me)
	}
	g.WithWriteLock(func() { _ = g.PhaseOutForEffect(uuid.Nil, sower) })
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if got := controllerOfCard(t, g, victim); got != opp {
		t.Errorf("the Sower phased out and the theft survived: controller %s, want %s (CR 702.26f)", got, opp)
	}
	if n := len(g.ScopedEffects); n != 0 {
		t.Errorf("%d scoped effects survive their source phasing out, want 0", n)
	}
}

// TestAnUnknownDurationIsRefused is the #1497 review's second finding.
// A duration's kind and condition are bare ints on disk, so a kind or
// a condition a newer build adds would otherwise restore as an effect
// that never ends, or fall through to "source on battlefield". Both
// are the rollback case, and both are refused.
func TestAnUnknownDurationIsRefused(t *testing.T) {
	cases := map[string]func(s *GameSnapshot){
		"scoped-effect duration kind": func(s *GameSnapshot) {
			s.ScopedEffects[0].Duration.Kind = DurationKind(99)
		},
		"scoped-effect duration condition": func(s *GameSnapshot) {
			s.ScopedEffects[0].Duration.Condition = DurationCondition(42)
		},
		"delayed-trigger duration kind": func(s *GameSnapshot) {
			d := Duration{Kind: DurationKind(99)}
			s.DelayedTriggers[0].Duration = &d
		},
	}
	for name, corrupt := range cases {
		t.Run(name, func(t *testing.T) {
			loose, strict := corruptAndRestore(t, corrupt)
			for which, err := range map[string]error{"Restore": loose, "RestoreStrict": strict} {
				if !errors.Is(err, ErrUnknownEffectKey) {
					t.Errorf("%s: err = %v, want ErrUnknownEffectKey", which, err)
				}
			}
		})
	}
}

// TestEveryDurationKindAndConditionIsKnown keeps the sentinels honest:
// a kind declared after the sentinel would be refused by the binary
// that declares it.
func TestEveryDurationKindAndConditionIsKnown(t *testing.T) {
	for _, k := range []DurationKind{UntilEndOfTurn, UntilYourNextTurn, ForAsLongAs, Indefinite, WhileInZone} {
		if !k.Known() {
			t.Errorf("duration kind %v is not Known — is it after durationKindEnd?", k)
		}
	}
	for _, c := range []DurationCondition{WhileSourceOnBattlefield, WhileYouControlSource,
		WhileYouControlSourceOnceItLands, WhileSourceRemainsTapped, WhilePinnedHasCounter,
		WhilePinnedRemainsTapped, WhilePinnedPowerAtMostSource, WhileSourceAttachedToPinned,
		WhileSourceOnceItLands, WhilePlayerIsMonarch, WhilePinnedIsEnchanted, WhilePinnedIsHaunted, WhilePinnedRemainsFaceDown} {
		if !c.Known() {
			t.Errorf("duration condition %d is not Known — is it after durationConditionEnd?", c)
		}
	}
	if durationKindEnd.Known() || durationConditionEnd.Known() {
		t.Error("a sentinel reports itself Known")
	}
}

// TestAnUnknownFieldOnARecordIsRefused: encoding/json drops a key it
// has no field for, and on these four types an unknown key is what a
// newer build's vocabulary looks like — a field a future mod kind
// reads, a duration field a future condition needs. Refused, not
// dropped (ADR 0041 P4, #1497 review).
func TestAnUnknownFieldOnARecordIsRefused(t *testing.T) {
	g := newActiveGame(t)
	id := pushScopedTestCreature(g, g.Seats[0].ID, 2, 2)
	registerScopedEffectForTest(t, g, id, []Mod{ModifyPTMod(1, 1)}, IndefiniteDuration())
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(rec map[string]any){
		"record":   func(rec map[string]any) { rec["fromTheFuture"] = true },
		"affected": func(rec map[string]any) { rec["affected"].([]any)[0].(map[string]any)["phaseTag"] = 1 },
		"mod":      func(rec map[string]any) { rec["mods"].([]any)[0].(map[string]any)["counterKind"] = "blight" },
		"duration": func(rec map[string]any) { rec["duration"].(map[string]any)["Unless"] = "blight" },
	}
	for name, corrupt := range cases {
		t.Run(name, func(t *testing.T) {
			var generic map[string]any
			if err := json.Unmarshal(raw, &generic); err != nil {
				t.Fatal(err)
			}
			corrupt(generic["scopedEffects"].([]any)[0].(map[string]any))
			bad, err := json.Marshal(generic)
			if err != nil {
				t.Fatal(err)
			}
			var snap GameSnapshot
			if err := json.Unmarshal(bad, &snap); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if _, err := snap.Restore(); !errors.Is(err, ErrUnknownEffectKey) {
				t.Errorf("Restore: err = %v, want ErrUnknownEffectKey", err)
			}
			if _, err := snap.RestoreStrict(); !errors.Is(err, ErrUnknownEffectKey) {
				t.Errorf("RestoreStrict: err = %v, want ErrUnknownEffectKey", err)
			}
		})
	}
	// The unaltered file is fine.
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	if _, err := snap.RestoreStrict(); err != nil {
		t.Errorf("an intact file was refused: %v", err)
	}
}
