package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_undercity_8089_test.go — #8089: Undercity
// Reaches's "whenever a creature deals combat damage to a player, its
// controller may draw a card" was a closure, so the batch it was in
// asked "can't yet compare" whatever was beside it. The row is a Do of
// TheDamagerControllerDraws now (Nelly Borca's step, #8577), and its
// "may" is described by its "yes" as Fecundity's is (#8298): the
// damaging creature's controller decides it.

var undercity8089 = effectstest.PlaneFixture{Oracle: "f3f5a033-d063-4250-9cfe-4c3c1a2725f1", Name: "Undercity Reaches", TypeLine: "Plane — Ravnica"}

func TestUndercityReachesDrawRowDeclaresTheDamagersDraw(t *testing.T) {
	for _, r := range game.CatalogTriggers(undercity8089.Oracle) {
		if r.Key != "Undercity Reaches — the creature's controller may draw a card" {
			continue
		}
		if fp := r.Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintDamagerControllerDraws || fp[0].N != 1 {
			t.Fatalf("footprint %+v, want the damaging creature's controller draws 1", fp)
		}
		return
	}
	t.Fatal("no draw row on Undercity Reaches")
}

// undercityHits seats Ongoing Investigation and two bears under the
// planar controller, and has both bears deal combat damage to an
// opponent at once: two Undercity draws beside one Clue. Extra runs
// before the damage.
func undercityHits(t *testing.T, extra func(g *game.Game, me, opp *game.Player) uuid.UUID) (g *game.Game, me, opp *game.Player) {
	t.Helper()
	g, _ = effectstest.NewPlaneGame(t, undercity8089)
	effectstest.AdvanceToMain(t, g)
	me, opp = g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Ongoing Investigation", "Enchantment", ongoingInvestigationOracle, false)
	a := effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "Bear B", 2, 2)
	var third uuid.UUID
	if extra != nil {
		third = extra(g, me, opp)
	}
	g.WithWriteLock(func() {
		for _, id := range []uuid.UUID{a, b} {
			g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: id, Target: opp.ID, Actor: me.ID, Amount: 2, Combat: true})
		}
		if third != uuid.Nil {
			g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: third, Target: me.ID, Actor: opp.ID, Amount: 2, Combat: true})
		}
	})
	g.RunStateChecksForTest()
	return g, me, opp
}

// Both draws are mine to decide and only have me draw; the Clue reads no
// card. Every order is the same game, so no prompt, and all three happen.
func TestUndercityReachesDrawsBesideOngoingInvestigationDoNotAsk(t *testing.T) {
	g, me, _ := undercityHits(t, nil)
	if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if n := effectstest.ItemsFromPlane(g, effectstest.PlaneID(g, undercity8089.Oracle)); n != 2 {
		t.Fatalf("%d Undercity Reaches triggers on the stack, want 2", n)
	}
	hand := handSize(g, me)
	clues := len(effectstest.BattlefieldIDsNamed(g, "Clue"))
	for i := 0; i < 8 && !effectstest.StackFullyEmpty(g); i++ {
		if len(g.PendingChoices) > 0 {
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
			continue
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := handSize(g, me) - hand; got != 2 {
		t.Errorf("drew %d, want Undercity's two draws", got)
	}
	if n := len(effectstest.BattlefieldIDsNamed(g, "Clue")) - clues; n != 1 {
		t.Errorf("%d Clues made, want 1", n)
	}
}

// An opponent's creature hits me in the same batch: they decide that
// draw and I decide mine, and a hidden card drawn before the other's
// decision is something they may know, so it asks.
func TestUndercityReachesDrawsForTwoPlayersStillAsk(t *testing.T) {
	g, _, _ := undercityHits(t, func(g *game.Game, _, opp *game.Player) uuid.UUID {
		return effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Undercity draws for two players didn't ask")
	} else if ch.TriggerOrderWhy == "" {
		t.Error("the prompt gives no reason")
	}
}
