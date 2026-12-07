package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_seam8_09_overstuffed_test.go — Overstuffed Bicycle Rack (S82 seam
// S8-09, #6479).

var s809Overstuffed = effectstest.PlaneFixture{Oracle: "0cb129d9-bd1e-42e7-820c-738a759cf6a3", Name: "Overstuffed Bicycle Rack", TypeLine: "Plane — Amsterdam"}

const s809OverstuffedCyclingRef = "grant:overstuffed-bicycle-rack/cycling:0:0"

func TestS809OverstuffedBicycleRackIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s809Overstuffed)
}

func TestS809OverstuffedBicycleRackGivesEveryHandCyclingTwo(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809Overstuffed)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.PushHandCardWithManaCost(me, "My Ogre", "Creature — Ogre", "{2}{R}")
	theirs := effectstest.PushHandCardWithManaCost(opp, "Their Ogre", "Creature — Ogre", "{2}{R}")
	g.BumpLayerVersionForTest()

	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, mine, 0, game.ActivateAbilityParams{Strict: true, Ref: s809OverstuffedCyclingRef}); err == nil {
		t.Fatal("cycled for {1}")
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, mine, 0, game.ActivateAbilityParams{Strict: true, Ref: s809OverstuffedCyclingRef}); err != nil {
		t.Fatalf("the planar controller cycles for {2}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(mine) {
		t.Error("the cycled card is not in the graveyard")
	}
	g.WithWriteLock(func() { g.Turn.PriorityHolder = opp.Seat })
	effectstest.FloatMana(t, g, opp, "{C}{C}")
	if err := g.ActivateCatalogAbility(opp.ID, theirs, 0, game.ActivateAbilityParams{Strict: true, Ref: s809OverstuffedCyclingRef}); err != nil {
		t.Fatalf("another player cycles their own card: %v", err)
	}
}

func TestS809OverstuffedBicycleRackLootsOnPlaneswalkWhenTaken(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g, _ := effectstest.NewPlaneGame(t, s809Overstuffed)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		drawn := g.TurnTallyFor(me.ID).CardsDrawn
		gy := me.Graveyard.Size()
		planeswalkToPlane(t, g, s809Overstuffed.Oracle)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerMayChoice(t, g, me.ID, yes)
		if yes {
			effectstest.DiscardFromHand(t, g, me.ID)
		}
		effectstest.PassPriorityAroundTable(t, g)
		gotDraw := g.TurnTallyFor(me.ID).CardsDrawn - drawn
		gotDiscard := me.Graveyard.Size() - gy
		if yes && (gotDraw != 1 || gotDiscard != 1) {
			t.Errorf("took the loot: drew %d, discarded %d; want 1 and 1", gotDraw, gotDiscard)
		}
		if !yes && (gotDraw != 0 || gotDiscard != 0) {
			t.Errorf("declined the loot: drew %d, discarded %d; want none", gotDraw, gotDiscard)
		}
	}
}

func TestS809OverstuffedBicycleRackLootsAtAnotherPlayersUpkeep(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809Overstuffed)
	effectstest.AdvanceToMain(t, g)
	next := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	effectstest.AdvanceToUpkeepOfSeat(t, g, next)
	them := g.Seats[next]
	if effectstest.LatestConfirmFor(g, them.ID) == nil {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if effectstest.LatestConfirmFor(g, them.ID) == nil {
		t.Fatal("no loot offer at the next player's upkeep")
	}
}

func TestS809OverstuffedBicycleRackChaosPumpsByCardsYouDrewThisTurn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809Overstuffed)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		_ = g.DrawNForEffect(me.ID, 2)
	})
	n := g.TurnTallyFor(me.ID).CardsDrawn
	if n == 0 {
		t.Fatal("no draws recorded")
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := effectstest.EffectivePTOf(t, g, bear); p != 2+n || tt != 2+n {
		t.Errorf("bear is %d/%d after chaos with %d draws, want %d/%d", p, tt, n, 2+n, 2+n)
	}
}

