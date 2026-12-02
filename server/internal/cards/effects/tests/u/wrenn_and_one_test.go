package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const wrennAndOneOracle = "7b587921-00d3-42c0-b295-b62310173390"

// wrennPlay plays Wrenn and One from the active player's hand as the land
// drop, in a main phase.
func wrennPlay(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.PushCatalogHandCard(me, "Wrenn and One", "Land Planeswalker — Wrenn", wrennAndOneOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("play Wrenn and One: %v", err)
	}
	return id
}

func TestWrennAndOneIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(wrennAndOneOracle)
	if !ok || spec.Name != "Wrenn and One" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// It is played as the land drop, enters with its loyalty, and is a land
// and a planeswalker.
func TestWrennAndOneIsPlayedAsALandWithLoyalty(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := wrennPlay(t, g)
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatal("Wrenn and One is not on the battlefield")
	}
	if !c.IsLand() || !c.IsPlaneswalker() {
		t.Errorf("Wrenn and One is land=%v planeswalker=%v, want both", c.IsLand(), c.IsPlaneswalker())
	}
	if n := effectstest.LoyaltyOf(g, id); n != 1 {
		t.Errorf("loyalty %d, want 1", n)
	}
	if g.LandsPlayedThisTurn[me.ID] != 1 {
		t.Errorf("lands played %d, want 1: it is the land drop", g.LandsPlayedThisTurn[me.ID])
	}
}

// It is a land play, not a spell: it never uses the stack, and it spends
// the turn's land drop, so a second one can't be played this turn.
func TestWrennAndOneUsesTheLandDrop(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	wrennPlay(t, g)
	if g.Stack.Size() != 0 {
		t.Errorf("the stack holds %d objects after the land play, want none", g.Stack.Size())
	}
	id := effectstest.PushCatalogHandCard(me, "Wrenn and One", "Land Planeswalker — Wrenn", wrennAndOneOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a second Wrenn and One was played in the same turn")
	}
}

// +1: it taps for {G} until your next turn.
func TestWrennAndOnePlusOneTapsForGreen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := wrennPlay(t, g)
	if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{}); err == nil {
		t.Fatal("Wrenn and One tapped for mana before its +1")
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("+1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.LoyaltyOf(g, id); n != 2 {
		t.Errorf("loyalty %d after +1, want 2", n)
	}
	if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap for {G}: %v", err)
	}
	if n := effectstest.PoolCount(me, "G"); n != 1 {
		t.Errorf("%d green in the pool, want 1", n)
	}
}

// −1 makes a Squirrel; with one loyalty it then dies to the state-based
// action.
func TestWrennAndOneMinusOneMakesASquirrel(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := wrennPlay(t, g)
	if err := g.ActivateCatalogAbility(me.ID, id, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("−1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Squirrel"); n != 1 {
		t.Errorf("%d Squirrels, want 1", n)
	}
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Error("Wrenn and One at 0 loyalty is still on the battlefield")
	}
}

// The −4 emblem adds {G} for each creature you control at the beginning
// of your precombat main phase.
func TestWrennAndOneEmblemAddsGreenPerCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	id := wrennPlay(t, g)
	g.WithWriteLock(func() { effectstest.BattlefieldCardPtr(t, g, id).Counters[game.CounterLoyalty] = 4 })
	if err := g.ActivateCatalogAbility(me.ID, id, 2, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("−4: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.EmblemsForPlayer(me.ID)) != 1 {
		t.Fatalf("emblems %+v, want one", g.EmblemsForPlayer(me.ID))
	}
	effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("setup: active seat %d, want 0", g.Turn.ActiveSeat)
	}
	effectstest.NextTurnOfMine(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PoolCount(me, "G"); n != 2 {
		t.Errorf("%d green in the pool, want 2 (two creatures)", n)
	}
}
