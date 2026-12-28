package game

import (
	"testing"

	"github.com/google/uuid"
)

// bedtime_story_test.go — the Saga keyword bedtime story (Night of the
// Flying Merfolk, Mystery Booster 2 playtest): "Don't put a lore counter on
// this Saga as it enters. Put a lore counter on it at the beginning of your
// end step rather than your main phase."

const (
	bedtimeOracle  = "bedtime-story-saga"
	ordinaryOracle = "ordinary-saga"
)

// bedtimeChapters is two chapter rows that never put anything on the
// stack: the tests count counters and chapter events, not effects.
func bedtimeChapters() []TriggeredAbility {
	never := func(Event, *Card, Characteristic, *Game) bool { return false }
	return []TriggeredAbility{
		{Chapter: 1, Watches: []EventKind{EventSagaChapter}, AppliesTo: never, Key: "I"},
		{Chapter: 2, Watches: []EventKind{EventSagaChapter}, AppliesTo: never, Key: "II"},
	}
}

func withBedtimeCatalog(t *testing.T) {
	t.Helper()
	defs := map[string]*CardDef{
		bedtimeOracle:  {BedtimeStory: true, Triggered: bedtimeChapters()},
		ordinaryOracle: {Triggered: bedtimeChapters()},
	}
	prev := CatalogLookup
	t.Cleanup(func() { CatalogLookup = prev })
	CatalogLookup = func(k string) *CardDef { return defs[k] }
}

func TestBedtimeStorySagaGetsNoEntryCounterAndAdvancesAtTheEndStep(t *testing.T) {
	withBedtimeCatalog(t)
	g := newActiveGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var bedtime, ordinary uuid.UUID
	g.WithWriteLock(func() {
		bedtime = pushBattlefieldForTest(g, me.ID, "Bedtime Saga", "Enchantment — Saga", bedtimeOracle)
		ordinary = pushBattlefieldForTest(g, me.ID, "Ordinary Saga", "Enchantment — Saga", ordinaryOracle)
		g.layerVersion.Add(1)
		g.sagaEntersWithLoreCounterLocked(bedtime, nil)
		g.sagaEntersWithLoreCounterLocked(ordinary, nil)
	})
	if got := counterOn(g, bedtime, CounterLore); got != 0 {
		t.Fatalf("bedtime story Saga entered with %d lore counters, want 0", got)
	}
	if got := counterOn(g, ordinary, CounterLore); got != 1 {
		t.Fatalf("ordinary Saga entered with %d lore counters, want 1 (CR 714.3a)", got)
	}
	g.WithWriteLock(func() { g.advanceSagasForActiveSeatLocked() })
	if got := counterOn(g, bedtime, CounterLore); got != 0 {
		t.Errorf("bedtime story Saga got %d lore counters at the precombat main phase, want 0", got)
	}
	if got := counterOn(g, ordinary, CounterLore); got != 2 {
		t.Errorf("ordinary Saga has %d lore counters after the precombat main phase, want 2 (CR 714.3c)", got)
	}
	g.WithWriteLock(func() { g.advanceBedtimeStorySagasForActiveSeatLocked() })
	if got := counterOn(g, bedtime, CounterLore); got != 1 {
		t.Errorf("bedtime story Saga has %d lore counters at the end step, want 1", got)
	}
	if got := counterOn(g, ordinary, CounterLore); got != 2 {
		t.Errorf("ordinary Saga has %d lore counters after the end step, want 2 (unchanged)", got)
	}
}

// The end step of the turn's own player only, through the real step
// cursor: an opponent's end step leaves the Saga alone.
func TestBedtimeStoryCounterComesWithItsControllersEndStepOnly(t *testing.T) {
	withBedtimeCatalog(t)
	g := newActiveGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var opp *Player
	for _, p := range g.Seats {
		if p.ID != me.ID {
			opp = p
		}
	}
	var mine, theirs uuid.UUID
	g.WithWriteLock(func() {
		mine = pushBattlefieldForTest(g, me.ID, "Bedtime Saga", "Enchantment — Saga", bedtimeOracle)
		theirs = pushBattlefieldForTest(g, opp.ID, "Their Bedtime Saga", "Enchantment — Saga", bedtimeOracle)
		g.layerVersion.Add(1)
	})
	for i := 0; i < 40 && g.Turn.Step != StepEnd; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if g.Turn.Step != StepEnd {
		t.Fatalf("never reached the end step (at %s)", g.Turn.Step)
	}
	if got := counterOn(g, mine, CounterLore); got != 1 {
		t.Errorf("my bedtime story Saga has %d lore counters at my end step, want 1", got)
	}
	if got := counterOn(g, theirs, CounterLore); got != 0 {
		t.Errorf("the opponent's bedtime story Saga has %d lore counters at my end step, want 0", got)
	}
	if n := countEventsOfKind(g, EventSagaChapter); n != 1 {
		t.Errorf("%d chapter events, want 1 (my Saga's chapter I)", n)
	}
}

// Bedtime story is read off the catalog entry: an ordinary Saga and a Saga
// with no entry (the sandbox Saga) do not have it.
func TestBedtimeStoryIsReadOffTheCatalogEntry(t *testing.T) {
	withBedtimeCatalog(t)
	c := &Card{Name: "Bedtime Saga", TypeLine: "Enchantment — Saga", OracleID: bedtimeOracle}
	if !sagaHasBedtimeStory(c) {
		t.Fatal("the bedtime story Saga does not read as one")
	}
	if sagaHasBedtimeStory(&Card{Name: "Ordinary Saga", TypeLine: "Enchantment — Saga", OracleID: ordinaryOracle}) {
		t.Error("an ordinary Saga reads as bedtime story")
	}
	if sagaHasBedtimeStory(&Card{Name: "Unknown Saga", TypeLine: "Enchantment — Saga"}) {
		t.Error("a Saga with no catalog entry reads as bedtime story")
	}
}
