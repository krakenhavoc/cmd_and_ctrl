package testsi

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const ignorantBlissOracle = "9cf12838-64fe-49c9-9181-e0f6118c0bf6"

func TestIgnorantBlissExilesTheHandThenReturnsItAtEndStepAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Hand.Cards = nil
	a := effectstest.HandCardOf(g, me, "A", "Sorcery", "{2}", "")
	b := effectstest.HandCardOf(g, me, "B", "Instant", "{1}", "")
	effectstest.StockLibraryFor(g, me, 5)
	effectstest.FloatForTest(g, me, "CR")
	id := effectstest.HandCardOf(g, me, "Ignorant Bliss", "Instant", "{1}{R}", ignorantBlissOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(a) || !g.Exile.Contains(b) {
		t.Fatal("the hand was not exiled")
	}
	if me.Hand.Size() != 0 {
		t.Errorf("hand has %d cards after the exile", me.Hand.Size())
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(a) || !me.Hand.Contains(b) {
		t.Error("the exiled cards did not return to hand")
	}
	if got := me.Hand.Size(); got != 3 {
		t.Errorf("hand %d, want 3 (two returned and a drawn card)", got)
	}
}

func TestIgnorantBlissWithAnEmptyHandStillDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Hand.Cards = nil
	effectstest.StockLibraryFor(g, me, 5)
	effectstest.FloatForTest(g, me, "CR")
	id := effectstest.HandCardOf(g, me, "Ignorant Bliss", "Instant", "{1}{R}", ignorantBlissOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != 1 {
		t.Errorf("hand %d, want 1 (the drawn card)", got)
	}
}
