package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d038_cards_test.go — Legions, gap batch d038 (#5609, S82). Every
// test plays the real catalog entry through the engine.

const (
	d038WallOfDeceit  = "73714a40-5e8d-4aea-87fe-5aa0db53d6ff"
	d038WallOfHope    = "e43055c7-2245-4544-b0b4-ee30dc1ebf14"
	d038Warbreak      = "40e5c7fe-4d7a-41c0-8b90-ea0b46a01c9d"
	d038WarpedResearc = "069862f9-f051-40cc-84f2-c0208873a34c"
	d038Weaver        = "bb2fca84-fc19-4c04-b146-1059aa975535"
	d038Wingbeat      = "857392fe-1ce6-4d53-b039-98339d292ebb"
	d038Hivemaster    = "20339b68-b617-45a6-b569-cc6231641e88"
	d038ZombieBrute   = "377177f3-65e5-4909-bf12-48a473b1861d"
	d038AuraExtract   = "84100106-1f97-4859-aadd-a35796ee000f"
	d038Willbender    = "0aae277e-e58e-4115-b5fd-0459451e17ec"
)

func TestD038EveryCardIsRegisteredFull(t *testing.T) {
	for name, oracle := range map[string]string{
		"Wall of Deceit": d038WallOfDeceit, "Wall of Hope": d038WallOfHope,
		"Warbreak Trumpeter": d038Warbreak, "Warped Researcher": d038WarpedResearc,
		"Weaver of Lies": d038Weaver, "Wingbeat Warrior": d038Wingbeat,
		"Wirewood Hivemaster": d038Hivemaster, "Zombie Brute": d038ZombieBrute,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered as %q, %v, caveats %v; want its name, Full and none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestD038MorphCostsArePrinted(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Wall of Deceit", d038WallOfDeceit, "{U}"},
		{"Warbreak Trumpeter", d038Warbreak, "{X}{X}{R}"},
		{"Weaver of Lies", d038Weaver, "{4}{U}"},
		{"Wingbeat Warrior", d038Wingbeat, "{2}{W}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s has the wrong morph cost: %+v", tc.name, ac)
		}
	}
}

// d038Count counts battlefield permanents with the given name.
func d038Count(g *game.Game, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			n++
		}
	}
	return n
}

func d038FaceDown(t *testing.T, g *game.Game, name, typeLine, oracle string, power, toughness int) (*game.Player, uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.S36CastFaceDown(t, g, name, typeLine, oracle, "morph", power, toughness)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	return me, id
}

func TestD038WarpedResearcherGainsFlyingAndShroudOnACycle(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	res := effectstest.B12Push(g, me.ID, "Warped Researcher", "Creature — Human Wizard Mutant", d038WarpedResearc, 3, 4)
	for _, kw := range []string{"flying", "shroud"} {
		if effectstest.HasEffectiveKeyword(t, g, res, kw) {
			t.Fatalf("Warped Researcher has %s before any cycling", kw)
		}
	}
	effectstest.SeedLibrary(me, "A", "B")
	effectstest.CycleFromHand(t, g, "Aura Extraction", "Instant", d038AuraExtract, "{C}{C}")
	effectstest.PassPriorityAroundTable(t, g)
	for _, kw := range []string{"flying", "shroud"} {
		if !effectstest.HasEffectiveKeyword(t, g, res, kw) {
			t.Errorf("Warped Researcher lacks %s after a cycle", kw)
		}
	}
}

func TestD038WallOfDeceitTurnsFaceDownAndBackUpForU(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	wall := effectstest.B12Push(g, me.ID, "Wall of Deceit", "Creature — Wall", d038WallOfDeceit, 0, 5)
	if !effectstest.HasEffectiveKeyword(t, g, wall, "defender") {
		t.Error("the Wall has no defender")
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, wall, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FaceDownCardForTest(t, g, wall)
	if !c.FaceDown || c.CurrentPower() != 2 || c.CurrentToughness() != 2 {
		t.Fatalf("the Wall is face down=%v %d/%d, want a face-down 2/2", c.FaceDown, c.CurrentPower(), c.CurrentToughness())
	}
	offer := game.TurnFaceUpOffer(c)
	if offer == nil || offer.Cost != "{U}" {
		t.Errorf("turn-face-up offer = %+v, want the morph cost {U}", offer)
	}
}

func TestD038WallOfHopeGainsLifeEqualToDamageDealtToIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	wall := effectstest.B12Push(g, me.ID, "Wall of Hope", "Creature — Wall", d038WallOfHope, 0, 3)
	life := me.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(wall, wall, 2); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life-life != 2 {
		t.Errorf("gained %d life, want 2", me.Life-life)
	}
}

func TestD038WarbreakTrumpeterMakesXGoblinsWhenTurnedUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, id := d038FaceDown(t, g, "Warbreak Trumpeter", "Creature — Goblin", d038Warbreak, 1, 1)
	before := d038Count(g, "Goblin")
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("R", "C", "C", "C", "C")...) })
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, XValue: 2}); err != nil {
		t.Fatalf("turn face up for X=2: %v", err)
	}
	if got := me.ManaPool.Total(); got != 0 {
		t.Errorf("%d mana left, want 0: X=2 costs {X}{X}{R} = 5", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := d038Count(g, "Goblin") - before; got != 2 {
		t.Errorf("%d Goblin tokens, want 2", got)
	}
}

func TestD038WeaverOfLiesTurnsMorphsFaceDown(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	morph := effectstest.MorphCardOnBattlefield(g, opp.ID, "Willbender", d038Willbender)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	me, id := d038FaceDown(t, g, "Weaver of Lies", "Creature — Beast", d038Weaver, 4, 4)
	effectstest.MkmMPTurnFaceUp(t, g, me, id, "U", "C", "C", "C", "C")
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, morph)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FaceDownCardForTest(t, g, morph); !c.FaceDown {
		t.Error("the targeted morph creature is still face up")
	}
	if c := effectstest.FaceDownCardForTest(t, g, bear); c.FaceDown {
		t.Error("the Bear was turned face down")
	}
	if c := effectstest.FaceDownCardForTest(t, g, id); c.FaceDown {
		t.Error("the Weaver turned itself face down")
	}
}

func TestD038WingbeatWarriorGivesATargetFirstStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 4, 4)
	me, id := d038FaceDown(t, g, "Wingbeat Warrior", "Creature — Bird Soldier Warrior", d038Wingbeat, 2, 1)
	effectstest.MkmMPTurnFaceUp(t, g, me, id, "W", "C", "C")
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, ogre)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, ogre, "first strike") {
		t.Error("the target did not gain first strike")
	}
	if !effectstest.HasEffectiveKeyword(t, g, id, "flying") {
		t.Error("the Warrior does not fly once face up")
	}
}

func TestD038WirewoodHivemasterMakesAnInsectForAnyOtherNontokenElf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Wirewood Hivemaster", "Creature — Elf", d038Hivemaster, 1, 1)
	before := d038Count(g, "Insect")
	// A token Elf does not trigger it.
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(opp.ID, effects.TokenCard("1/1 green Elf Warrior"), 1) })
	if effectstest.B18TriggerPromptCount(g, me.ID) != 0 {
		t.Fatal("a token Elf triggered the Hivemaster")
	}
	effectstest.CastWithCost(t, g, "A Second Elf", "Creature — Elf", "{1}{G}", "")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := d038Count(g, "Insect") - before; got != 1 {
		t.Errorf("%d Insect tokens, want 1", got)
	}
}

func TestD038ZombieBruteAmplifiesPerRevealedZombie(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	z := effectstest.HandCard(me, "A Zombie", "Creature — Zombie")
	effectstest.HandCard(me, "Not a Zombie", "Creature — Bear")
	id := effectstest.CastWithCost(t, g, "Zombie Brute", "Creature — Zombie", "{6}{B}", d038ZombieBrute)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.EntryRevealChoiceFor(g, me.ID); c == nil {
		t.Fatal("no amplify reveal prompt")
	}
	effectstest.AnswerEntryReveal(t, g, me.ID, z)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterOn(g, id, game.CounterPlusOne); got != 1 {
		t.Errorf("%d counters, want 1", got)
	}
	if !effectstest.HasEffectiveKeyword(t, g, id, "trample") {
		t.Error("the Brute lacks trample")
	}
}
