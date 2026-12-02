package game

import (
	"testing"

	"github.com/google/uuid"
)

// base_pt_counters_test.go — base power and base toughness counters (Two
// by Four, #5465): a layer-7b set at the moment the counter is put on.

func basePTOf(t *testing.T, g *Game, id uuid.UUID) (power, toughness int) {
	t.Helper()
	found := false
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		if c, ok := g.battlefieldCardLocked(id); ok {
			power, toughness, found = c.CurrentPower(), c.CurrentToughness(), true
		}
	})
	if !found {
		t.Fatalf("card %s not on battlefield", id)
	}
	return power, toughness
}

func TestBasePowerCounterSetsBasePowerInLayer7b(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := pushTypedTestCard(g, Card{
		Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Owner: me.ID, Controller: me.ID,
	})
	// An earlier set (base power 1) is overridden by the counter.
	registerScopedEffectForTest(t, g, bear, []Mod{SetBasePowerMod(1)}, IndefiniteDuration())
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(bear, BasePowerCounter(4), 1) })
	if p, tg := basePTOf(t, g, bear); p != 4 || tg != 2 {
		t.Fatalf("with a base power 4 counter: %d/%d, want 4/2", p, tg)
	}
	// 7c and the +1/+1 counters apply on top of it.
	registerScopedEffectForTest(t, g, bear, []Mod{ModifyPTMod(1, 1)}, IndefiniteDuration())
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(bear, CounterPlusOne, 1) })
	if p, tg := basePTOf(t, g, bear); p != 6 || tg != 4 {
		t.Fatalf("with a pump and a +1/+1 counter: %d/%d, want 6/4", p, tg)
	}
	// A base toughness counter sets toughness the same way.
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(bear, BaseToughnessCounter(4), 1) })
	if p, tg := basePTOf(t, g, bear); p != 6 || tg != 6 {
		t.Fatalf("with both counters: %d/%d, want 6/6", p, tg)
	}
	// A later set overrides the counter.
	registerScopedEffectForTest(t, g, bear, []Mod{SetBasePowerMod(0)}, IndefiniteDuration())
	if p, _ := basePTOf(t, g, bear); p != 2 {
		t.Fatalf("after a later base power 0: power %d, want 2 (0 +1 +1)", p)
	}
	// Removing the base toughness counter ends its effect.
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(bear, BaseToughnessCounter(4), -1) })
	if _, tg := basePTOf(t, g, bear); tg != 4 {
		t.Fatalf("with the base toughness counter gone: toughness %d, want 4 (2 +1 +1)", tg)
	}
	if !IsBasePTCounter("base power 4") || IsBasePTCounter("+1/+1") || IsBasePTCounter("base power x") {
		t.Fatal("IsBasePTCounter misreads a kind")
	}
}
