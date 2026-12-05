package testso

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// old_f089_cards_test.go — gap7 batch f089 (Baldur's Gate Heroes): the five
// Shadowhearts, the four Skanos Vassals and Sarevok, Mighty Usurper.

const (
	f089SarevokOracle = "ba2fdfb6-0a8b-440f-9582-1fa689f96720"
	f089GravesOracle  = "ed8336af-86e7-4261-bcae-795b0434a450"
	f089OrderOracle   = "ab2eb85c-a7ed-407e-b1b1-210735f8897c"
	f089TrickOracle   = "d92b853b-433b-4c76-9d39-d6796be8adda"
	f089TwilightOrcl  = "622ac20e-593a-4ef5-80b1-e717ba431b5a"
	f089WarOracle     = "7e124d4d-ca0c-4c26-b3b4-8b3665dd0a5b"
	f089BlackOracle   = "fb01a94f-4d8d-471d-b8e7-dce232af073d"
	f089BlueOracle    = "a49f5823-23dd-497a-a557-3477fe764a72"
	f089GreenOracle   = "26bf02c8-4478-4a18-8e40-793041030b98"
	f089RedOracle     = "6a421d7e-94e1-458e-a12a-5fcb46f0bcce"
	f089ClericType    = "Legendary Creature — Human Elf Cleric"
	f089DragonType    = "Legendary Creature — Dragon Ranger"
)

func TestOldF089CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f089SarevokOracle: "Sarevok, Mighty Usurper",
		f089GravesOracle:  "Shadowheart, Cleric of Graves",
		f089OrderOracle:   "Shadowheart, Cleric of Order",
		f089TrickOracle:   "Shadowheart, Cleric of Trickery",
		f089TwilightOrcl:  "Shadowheart, Cleric of Twilight",
		f089WarOracle:     "Shadowheart, Cleric of War",
		f089BlackOracle:   "Skanos, Black Dragon Vassal",
		f089BlueOracle:    "Skanos, Blue Dragon Vassal",
		f089GreenOracle:   "Skanos, Green Dragon Vassal",
		f089RedOracle:     "Skanos, Red Dragon Vassal",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldF089ShadowheartDealsOneDamageToEachPlayerAtYourEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Shadowheart, Cleric of Graves", f089ClericType, f089GravesOracle, 4, 4)
	before := effectstest.LifeOfOpponents(g)
	myLife := effectstest.LifeOf(g, me.ID)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	// The controller takes 1 and lifelink gains 1 for each of the four hits.
	if got := effectstest.LifeOf(g, me.ID); got != myLife-1+4 {
		t.Errorf("controller life %d, want %d", got, myLife-1+4)
	}
	if got := effectstest.LifeOf(g, opp.ID); got != before[0]-1 {
		t.Errorf("opponent life %d, want %d", got, before[0]-1)
	}
}

func TestOldF089ShadowheartOfOrderMakesAKnightWhenYouLoseLifeOnYourTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	sh := effectstest.B12Push(g, me.ID, "Shadowheart, Cleric of Order", f089ClericType, f089OrderOracle, 4, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.GainLifeNow(t, g, sh, me, 3)
	effectstest.GainLifeNow(t, g, sh, opp, -2)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldByName(g, "Knight"); n != 0 {
		t.Fatalf("gaining life or an opponent losing it made %d Knights, want 0", n)
	}
	effectstest.GainLifeNow(t, g, sh, me, -2)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldByName(g, "Knight"); n != 1 {
		t.Fatalf("%d Knights after losing life, want 1", n)
	}
	k := effectstest.BattlefieldTokenNamed(t, g, "Knight")
	if k.Power != 2 || k.Toughness != 2 || len(k.Colors) != 1 || k.Colors[0] != "W" {
		t.Errorf("Knight is %d/%d %v, want a 2/2 white one", k.Power, k.Toughness, k.Colors)
	}
}

func TestOldF089ShadowheartIgnoresLifeLostOnAnotherPlayersTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMainOf(t, g, 1)
	sh := effectstest.B12Push(g, me.ID, "Shadowheart, Cleric of Order", f089ClericType, f089OrderOracle, 4, 4)
	effectstest.GainLifeNow(t, g, sh, me, -2)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldByName(g, "Knight"); n != 0 {
		t.Errorf("%d Knights on seat %v turn, want 0", n, opp.ID)
	}
}

func TestOldF089ShadowheartOfTrickeryDrawsOnceForEachLoss(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	trick := effectstest.B12Push(g, me.ID, "Shadowheart, Cleric of Trickery", f089ClericType, f089TrickOracle, 4, 4)
	effectstest.AdvanceToMain(t, g)
	hand := len(me.Hand.Cards)
	effectstest.GainLifeNow(t, g, trick, me, -1)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.GainLifeNow(t, g, trick, me, -4)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards); got != hand+2 {
		t.Errorf("hand %d, want %d: one card per loss", got, hand+2)
	}
}

func TestOldF089ShadowheartOfTwilightGrowsWhenYouLoseLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	twi := effectstest.B12Push(g, me.ID, "Shadowheart, Cleric of Twilight", f089ClericType, f089TwilightOrcl, 4, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.GainLifeNow(t, g, twi, me, -1)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PlusOneCounters(g, twi); n != 1 {
		t.Errorf("Twilight has %d counters, want 1", n)
	}
}

func TestOldF089ShadowheartOfTwilightCantBeBlockedByPowerTwoOrLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	twi := effectstest.B12Push(g, me.ID, "Shadowheart, Cleric of Twilight", f089ClericType, f089TwilightOrcl, 4, 4)
	small := effectstest.PushVanillaCreature(g, opp.ID, "Power Two", 2, 2)
	big := effectstest.PushVanillaCreature(g, opp.ID, "Power Three", 3, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, twi)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	effectstest.BrRefusal(t, g.DeclareBlocker(small, twi), game.BlockReasonCantBeBlockedBy)
	if err := g.DeclareBlocker(big, twi); err != nil {
		t.Fatalf("a power 3 creature blocks: %v", err)
	}
}

func TestOldF089ShadowheartOfWarDealsThatMuchToEachOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	war := effectstest.B12Push(g, me.ID, "Shadowheart, Cleric of War", f089ClericType, f089WarOracle, 4, 4)
	effectstest.AdvanceToMain(t, g)
	myLife := effectstest.LifeOf(g, me.ID)
	before := effectstest.LifeOfOpponents(g)
	effectstest.GainLifeNow(t, g, war, me, -3)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != myLife-3 {
		t.Errorf("controller life %d, want %d (the damage is to opponents only)", got, myLife-3)
	}
	for i, p := range []*game.Player{opp, g.Seats[2], g.Seats[3]} {
		if got := effectstest.LifeOf(g, p.ID); got != before[i]-3 {
			t.Errorf("opponent %d life %d, want %d", i, got, before[i]-3)
		}
	}
}

func TestOldF089SkanosRedGivesAnotherAttackerFirstStrikeAndItsPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	sk := effectstest.B12Push(g, me.ID, "Skanos, Red Dragon Vassal", f089DragonType, f089RedOracle, 5, 5)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, sk, bear)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no attack-trigger target prompt")
	}
	if effectstest.HasID(pick.PickTargetCards, sk) {
		t.Error("Skanos offered itself as a target")
	}
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 7 || tough != 2 {
		t.Errorf("the Bear is %d/%d, want 7/2", p, tough)
	}
	if !effectstest.HasKeywordOf(g, bear, "first strike") {
		t.Error("the Bear did not gain first strike")
	}
}

func TestOldF089SkanosBlueBlackGrantTheirKeyword(t *testing.T) {
	for _, tc := range []struct{ name, oracle, kw string }{
		{"Skanos, Blue Dragon Vassal", f089BlueOracle, "flying"},
		{"Skanos, Black Dragon Vassal", f089BlackOracle, "menace"},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		sk := effectstest.B12Push(g, me.ID, tc.name, f089DragonType, tc.oracle, 4, 4)
		bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
		effectstest.AdvanceToMain(t, g)
		effectstest.DeclareAttack(t, g, opp.ID, sk, bear)
		effectstest.PickCard(t, g, me.ID, bear)
		effectstest.PassPriorityAroundTable(t, g)
		if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 6 {
			t.Errorf("%s: the Bear has power %d, want 6", tc.name, p)
		}
		if !effectstest.HasKeywordOf(g, bear, tc.kw) {
			t.Errorf("%s: the Bear did not gain %s", tc.name, tc.kw)
		}
	}
}

func TestOldF089SkanosGreenUntapsAnotherAttackerAndPumpsIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	sk := effectstest.B12Push(g, me.ID, "Skanos, Green Dragon Vassal", f089DragonType, f089GreenOracle, 6, 6)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, sk, bear)
	if !effectstest.BattlefieldTapped(g, bear) {
		t.Fatal("the Bear should be tapped from attacking")
	}
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldTapped(g, bear) {
		t.Error("the Bear is still tapped")
	}
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 8 {
		t.Errorf("the Bear has power %d, want 8", p)
	}
}

func TestOldF089SarevokPumpsATargetByCreatureCardsInYourGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	sar := effectstest.B12Push(g, me.ID, "Sarevok, Mighty Usurper", f089DragonType, f089SarevokOracle, 4, 4)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.PushGraveyardCreature(g, me.ID, "Dead A", "{1}")
	effectstest.PushGraveyardCreature(g, me.ID, "Dead B", "{1}")
	effectstest.PushGraveyardCardWithTypeLine(g, me.ID, "A Sorcery", "Sorcery")
	_ = sar
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 4 {
		t.Errorf("the Bear has power %d, want 4 (+2 for two creature cards)", p)
	}
	if !effectstest.HasKeywordOf(g, bear, "trample") {
		t.Error("the Bear did not gain trample")
	}
}
