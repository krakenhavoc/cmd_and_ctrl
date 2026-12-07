package game

import (
	"testing"

	"github.com/google/uuid"
)

// primeval_counters_test.go — the primeval counter and deworded (S82
// GAP8b, #6479, Muraganda Eldrazi). The card-driven half is in
// cards/effects/tests.

// A creature with a primeval counter loses its keywords, and no grant,
// earlier or later, and no keyword counter gives it one back. The counter
// stays on.
func TestPrimevalCounterLosesAllAndCantGain(t *testing.T) {
	steppedClock(t)
	g := newActiveGame(t)
	me := g.Seats[0].ID
	id := pushScopedTestCreature(g, me, 2, 2)
	registerScopedEffectForTest(t, g, id, []Mod{AddKeywordsMod("lifelink")}, IndefiniteDuration())
	if !hasKeywordNow(t, g, id, "lifelink") {
		t.Fatal("baseline: the grant gives lifelink")
	}
	addCounterForTest(t, g, id, CounterPrimeval, 1)
	registerScopedEffectForTest(t, g, id, []Mod{AddKeywordsMod("flying")}, IndefiniteDuration())
	addCounterForTest(t, g, id, CounterTrample, 1)
	ch := scopedEffectChar(t, g, id)
	if len(ch.Abilities) != 0 || !ch.AbilitiesRemoved {
		t.Errorf("abilities %v (removed %v), want none", ch.Abilities, ch.AbilitiesRemoved)
	}
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ := g.battlefieldCardLocked(id)
		if c.Counters[CounterPrimeval] != 1 || !c.HasNoAbilities() {
			t.Errorf("counters %v, HasNoAbilities %v", c.Counters, c.HasNoAbilities())
		}
	})
	// The counter gone, the abilities are back.
	addCounterForTest(t, g, id, CounterPrimeval, -1)
	for _, kw := range []string{"lifelink", "flying", "trample"} {
		if !hasKeywordNow(t, g, id, kw) {
			t.Errorf("without the counter the creature lacks %s", kw)
		}
	}
}

// The rule is about a creature: a noncreature permanent with the counter
// keeps its abilities.
func TestPrimevalCounterOnANoncreatureDoesNothing(t *testing.T) {
	steppedClock(t)
	g := newActiveGame(t)
	id := uuid.New()
	g.Battlefield.PushTop(Card{InstanceID: id, Name: "Relic", TypeLine: "Artifact",
		Owner: g.Seats[0].ID, Controller: g.Seats[0].ID, Keywords: []string{"indestructible"}})
	g.WithWriteLock(func() {
		g.EmitEvent(Event{Kind: EventZoneMove, CardID: id, OldZone: ZoneHand, NewZone: ZoneBattlefield})
	})
	addCounterForTest(t, g, id, CounterPrimeval, 1)
	if !hasKeywordNow(t, g, id, "indestructible") {
		t.Error("a noncreature artifact with a primeval counter lost its abilities")
	}
}

// Deworded counts as no abilities while the keywords still apply; without
// deworded the same creature has abilities.
func TestDewordedCountsAsNoAbilities(t *testing.T) {
	steppedClock(t)
	g := newActiveGame(t)
	me := g.Seats[0].ID
	id := pushScopedTestCreature(g, me, 2, 2)
	registerScopedEffectForTest(t, g, id, []Mod{AddKeywordsMod("flying")}, IndefiniteDuration())
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ := g.battlefieldCardLocked(id)
		if c.HasNoAbilities() {
			t.Error("a flying creature has no abilities")
		}
	})
	registerScopedEffectForTest(t, g, id, []Mod{AddKeywordsMod(KeywordDeworded)}, IndefiniteDuration())
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ := g.battlefieldCardLocked(id)
		if !c.HasNoAbilities() || !HasKeyword(c, "flying") {
			t.Errorf("deworded: HasNoAbilities %v, flying %v", c.HasNoAbilities(), HasKeyword(c, "flying"))
		}
	})
	if !canonicalKeywords[KeywordDeworded] {
		t.Error("deworded is not a canonical keyword")
	}
}
