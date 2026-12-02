package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// two_by_four_test.go — #5465: "Choose one or both — Put a base power 4
// counter on target creature. Put a base toughness 4 counter on target
// creature."

const oracleTwoByFour = "cf526a2c-e0db-43f6-b237-9b19e2ad4ff3"

func twoByFourCast(t *testing.T, g *game.Game, modes []int, targets ...uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Two by Four", TypeLine: "Instant", OracleID: oracleTwoByFour, Owner: me.ID, Controller: me.ID})
	var refs []game.TargetRef
	for _, tg := range targets {
		refs = append(refs, game.TargetRef{Kind: game.TargetCard, ID: tg})
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Modes: modes, Targets: refs}); err != nil {
		t.Fatalf("cast Two by Four: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// TestTwoByFourBothModesMakeAFourByFour — both bullets on one 2/2 with a
// +1/+1 counter: base 4/4, so 5/5.
func TestTwoByFourBothModesMakeAFourByFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.SeedBear(g, me.ID)
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(bear, "+1/+1", 1) })
	twoByFourCast(t, g, []int{0, 1}, bear, bear)
	if p, tg := effectstest.MkmB1PT(t, g, bear); p != 5 || tg != 5 {
		t.Fatalf("the bear is %d/%d, want 5/5 (base 4/4 and a +1/+1 counter)", p, tg)
	}
	c := effectstest.FindCardAnywhere(t, g, bear)
	if c.Counters[game.BasePowerCounter(4)] != 1 || c.Counters[game.BaseToughnessCounter(4)] != 1 {
		t.Fatalf("counters %v", c.Counters)
	}
}

// TestTwoByFourOneModeOnEachOfTwoCreatures — the power bullet on one
// creature and the toughness bullet on another.
func TestTwoByFourOneModeOnEachOfTwoCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	a, b := effectstest.SeedBear(g, me.ID), effectstest.SeedBear(g, me.ID)
	twoByFourCast(t, g, []int{0, 1}, a, b)
	if p, tg := effectstest.MkmB1PT(t, g, a); p != 4 || tg != 2 {
		t.Fatalf("the first bear is %d/%d, want 4/2", p, tg)
	}
	if p, tg := effectstest.MkmB1PT(t, g, b); p != 2 || tg != 4 {
		t.Fatalf("the second bear is %d/%d, want 2/4", p, tg)
	}
}

// TestTwoByFourToughnessOnly — one bullet alone.
func TestTwoByFourToughnessOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.SeedBear(g, me.ID)
	twoByFourCast(t, g, []int{1}, bear)
	if p, tg := effectstest.MkmB1PT(t, g, bear); p != 2 || tg != 4 {
		t.Fatalf("the bear is %d/%d, want 2/4", p, tg)
	}
}
