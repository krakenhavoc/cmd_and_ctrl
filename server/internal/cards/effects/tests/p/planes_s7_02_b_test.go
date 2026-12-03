package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_s7_02_b_test.go — more GAP7 f197–f200 cards (seam S7-02, #6479).

var (
	s702PizzaParlor = effectstest.PlaneFixture{Oracle: "0313f39f-e6af-497a-8f7a-500cd43cbd4d", Name: "Pizza Parlor", TypeLine: "Plane — New York"}
	s702Slices      = effectstest.PlaneFixture{Oracle: "701361ae-d3c0-4fba-bccd-2f2464911c6f", Name: "That's Enough Slices", TypeLine: "Phenomenon"}
	s702LilGiri     = effectstest.PlaneFixture{Oracle: "5b35fbd0-65a0-4973-b2c9-841b11c0d426", Name: "Li'l Giri Saves the Day", TypeLine: "Plane — Secret Lair"}
	s702SansMercy   = effectstest.PlaneFixture{Oracle: "acda5786-0a30-4fc4-accb-dd3485d11336", Name: "sAnS mERcY", TypeLine: "pLAnE — sECreT LaIR"}
)

const s702PersonalDecoyOracle = "f2134b18-6f6e-44a6-8830-11326279e324"

func TestS702MoreCardsAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s702PizzaParlor, s702Slices, s702LilGiri, s702SansMercy,
		effectstest.PlaneFixture{Oracle: s702PersonalDecoyOracle, Name: "Personal Decoy"})
}

// s702SetRolls makes `player` have rolled the planar die n times this turn.
func s702SetRolls(g *game.Game, player uuid.UUID, n int) {
	g.WithWriteLock(func() {
		g.Planechase.RolledTurnSeq = g.Turn.Seq
		g.Planechase.Rolled = []game.PlanarRollCount{{Player: player, N: n}}
	})
}

func TestS702PizzaParlorFeedsNontokenEntriesAndPumpsBySacrifices(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s702PizzaParlor)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.EnterFromHand(t, g, me.ID, "Bear", "Creature — Bear", "")
	effectstest.EnterFromHand(t, g, opp.ID, "Their Bear", "Creature — Bear", "")
	effectstest.PassPriorityAroundTable(t, g)
	foods := s702Tokens(g, me.ID, "Food")
	if len(foods) != 1 || len(s702Tokens(g, opp.ID, "Food")) != 0 {
		t.Fatalf("%d Foods for the planar controller (want 1), %d for the opponent (want 0)", len(foods), len(s702Tokens(g, opp.ID, "Food")))
	}
	bear := effectstest.B12Creature(g, me.ID, "Other Bear", "Creature — Bear", 2, 2)
	rock := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if ch == nil {
		t.Fatal("no sacrifice prompt")
	}
	if err := g.ResolveOwnPermanents(ch.ID, me.ID, []uuid.UUID{foods[0].InstanceID, rock}); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("the chosen artifact was not sacrificed")
	}
	if c := effectstest.LayeredCard(t, g, bear); c.CurrentPower() != 4 || !effectstest.HasEffectiveKeyword(t, g, bear, "haste") {
		t.Errorf("bear is %d/%d after two sacrifices, want 4/4 with haste", c.CurrentPower(), c.CurrentToughness())
	}
}

func TestS702ThatsEnoughSlicesGivesTheLowestLifeTwoPizzas(t *testing.T) {
	g, _ := encounterPhenomenon(t, s702Slices)
	g.Seats[1].Life, g.Seats[2].Life = 12, 12
	resolveEncounter(t, g, s702Slices)
	for i, p := range g.Seats {
		want := 1
		if i == 1 || i == 2 {
			want = 2
		}
		pizzas := s702Tokens(g, p.ID, "Pizza")
		if len(pizzas) != want {
			t.Errorf("seat %d has %d Pizzas, want %d", i, len(pizzas), want)
			continue
		}
		if c := pizzas[0]; !c.IsArtifact() || !c.HasSubtype("Food") {
			t.Errorf("seat %d's Pizza is %q", i, c.TypeLine)
		}
	}
	// A Pizza gains 6.
	me := g.Seats[g.Turn.ActiveSeat]
	pizza := s702Tokens(g, me.ID, "Pizza")[0].InstanceID
	before := me.Life
	effectstest.RavB2MustActivate(t, g, me.ID, pizza, 0, game.ActivateAbilityParams{}, "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != before+6 {
		t.Errorf("life %d after a Pizza, want %d", me.Life, before+6)
	}
}

func TestS702LilGiriIsProtectedAndGrowsByTheRolls(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s702LilGiri)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	planeswalkToPlane(t, g, s702LilGiri.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	giris := s702Tokens(g, me.ID, "Li'l Giri")
	if len(giris) != 1 {
		t.Fatalf("%d Li'l Giri tokens, want 1", len(giris))
	}
	giri := giris[0].InstanceID
	lc := effectstest.LayeredCard(t, g, giri)
	if !lc.IsLegendary() || !lc.HasSubtype("Food") || !lc.IsCreature() || !lc.IsArtifact() || lc.CurrentPower() != 1 {
		t.Errorf("Li'l Giri is %q %d/%d", lc.TypeLine, lc.CurrentPower(), lc.CurrentToughness())
	}
	if !effectstest.HasEffectiveKeyword(t, g, giri, "hexproof") || !effectstest.HasEffectiveKeyword(t, g, giri, "indestructible") {
		t.Error("the legendary Food token lacks hexproof or indestructible")
	}
	food := effectstest.B12Permanent(g, me.ID, "Food", "Token Artifact — Food")
	if effectstest.HasEffectiveKeyword(t, g, food, "hexproof") {
		t.Error("a nonlegendary Food has hexproof")
	}

	s702SetRolls(g, me.ID, 3)
	rollChaos(t, g, me.ID)
	effectstest.AnswerPickTarget(t, g, giri)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, giri); c.CurrentPower() != 4 {
		t.Errorf("Li'l Giri is %d/%d after three rolls' counters, want 4/4", c.CurrentPower(), c.CurrentToughness())
	}
}

func TestS702SansMercyDestroysEachChosenNonblackCreatureAndPunishesPerRoll(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s702SansMercy)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirA := effectstest.B12Creature(g, opp.ID, "Bear A", "Creature — Bear", 2, 2)
	theirB := effectstest.B12Creature(g, opp.ID, "Bear B", "Creature — Bear", 2, 2)
	planeswalkToPlane(t, g, s702SansMercy.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, opp.ID)
	if ch == nil {
		t.Fatal("the player with two nonblack creatures was not asked")
	}
	if err := g.ResolveChooseCards(ch.ID, opp.ID, []uuid.UUID{theirB}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirB) || !g.Battlefield.Contains(theirA) {
		t.Errorf("after the choice: mine %v, B %v, A %v; want only A left",
			g.Battlefield.Contains(mine), g.Battlefield.Contains(theirB), g.Battlefield.Contains(theirA))
	}

	// No roll this turn: chaos from an effect does nothing.
	lifeBefore := opp.Life
	g.WithWriteLock(func() { g.ChaosEnsuesForEffect(me.ID, uuid.Nil) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, opp.ID) != nil || opp.Life != lifeBefore {
		t.Fatal("the punisher ran with no roll this turn")
	}

	s702SetRolls(g, me.ID, 2)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	answered := 0
	for i := 0; i < 20; i++ {
		var next *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceOptionPick {
				next = c
			}
		}
		if next == nil {
			break
		}
		if next.Chooser == me.ID {
			t.Fatal("the planar controller was asked")
		}
		effectstest.AnswerOptionPick(t, g, next.Chooser, 0)
		answered++
	}
	if answered != 6 || opp.Life != lifeBefore-6 {
		t.Errorf("%d questions answered (want 2 repetitions × 3 opponents), opponent at %d (want %d)", answered, opp.Life, lifeBefore-6)
	}
}

func TestS702PersonalDecoyLoyaltyExileAndCantBeAttacked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.Life = 23
	decoy := effectstest.EnterFromHand(t, g, me.ID, "Personal Decoy", "Planeswalker — Duck", s702PersonalDecoyOracle)
	c, _ := g.LookupCardForEffect(decoy)
	if c.Counters[game.CounterLoyalty] != 23 {
		t.Fatalf("Personal Decoy entered with %d loyalty, want 23", c.Counters[game.CounterLoyalty])
	}
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToDeclareAttackersOf(t, g, 1)
	if err := g.DeclareAttacker(bear, me.ID); err == nil {
		t.Error("a creature attacked Personal Decoy's controller")
	}
	if err := g.DeclareAttacker(bear, g.Seats[2].ID); err != nil {
		t.Errorf("attacking another player: %v", err)
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(decoy); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	if me.Graveyard.Contains(decoy) || !effectstest.InExile(g, decoy) {
		t.Error("Personal Decoy left the battlefield and was not exiled")
	}
}

var s702Samut = effectstest.PlaneFixture{Oracle: "05d2936f-d81e-44d9-adcd-9affd0be2972", Name: "Samut's Training Grounds", TypeLine: "Plane — Amonkhet"}

func TestS702SamutsTrainingGroundsHasteAndChaosEvasion(t *testing.T) {
	requirePlaneRegisteredFull(t, s702Samut)
	g, _ := effectstest.NewPlaneGame(t, s702Samut)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	hasty := effectstest.B12Creature(g, opp.ID, "Their Hasty Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(opp.ID, hasty, game.CounterHaste, 1) })
	if !effectstest.HasEffectiveKeyword(t, g, mine, "haste") || effectstest.HasEffectiveKeyword(t, g, theirs, "haste") {
		t.Fatal("haste went to the wrong creatures")
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(mine, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(theirs, mine); err == nil {
		t.Error("a creature without haste blocked after chaos")
	}
	if err := g.DeclareBlocker(hasty, mine); err != nil {
		t.Errorf("a creature with haste could not block: %v", err)
	}
}
