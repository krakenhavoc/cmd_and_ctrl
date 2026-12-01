package game

import (
	"testing"

	"github.com/google/uuid"
)

// budgeted_shields_spent_test.go — S82 seam "counter-spending-prevention-
// static" (#5458): budgeted_shields.go shape 4, a prevention static whose
// budget is its own counters, one removed for each 1 damage it prevents
// (ReplacementEffect.BudgetSpent, Rock Hydra). The catalog row is rebuilt
// here because internal/game cannot import cards/effects; the card is
// driven in effects/tests.

const spentHydraKey = "test-spent-budget-hydra"

// stubSpentHydra registers the Rock Hydra shape under spentHydraKey.
func stubSpentHydra(t *testing.T) {
	t.Helper()
	stubCatalogReplacements(t, map[string][]ReplacementEffect{
		spentHydraKey: {{
			Watches:        []EventKind{EventDealDamage},
			Prevention:     true,
			BudgetCounters: CounterPlusOne,
			BudgetSpent:    true,
			AppliesTo: func(ev *ReplacementEvent, g *Game, src *Card) bool {
				return src != nil && ev.Kind == RepEventDamage && ev.DamageAmount > 0 &&
					ev.DamageTarget == src.InstanceID && src.Counters[CounterPlusOne] > 0 &&
					g.StaticBudgetOpenToLocked(src, ev)
			},
			Controller: func(_ *ReplacementEvent, _ *Game, src *Card) uuid.UUID { return src.Controller },
			Label:      "Test Hydra",
		}},
	})
}

// spentHydra puts a tough creature with the shape and `n` +1/+1 counters
// under `me`.
func spentHydra(g *Game, me *Player, n int) uuid.UUID {
	id := pushToughCreature(g, me, "Test Hydra")
	c := findBattlefieldCard(g, id)
	c.OracleID = spentHydraKey
	c.Counters = map[string]int{CounterPlusOne: n}
	return id
}

func plusOnesOn(g *Game, id uuid.UUID) int {
	c := findBattlefieldCard(g, id)
	if c == nil {
		return -1
	}
	return c.Counters[CounterPlusOne]
}

// CR 615.1a, 615.7: each 1 damage removes a counter and is prevented while
// a counter is left; the rest is dealt normally.
func TestCR6157SpentBudgetRemovesACounterForEachDamagePrevented(t *testing.T) {
	stubSpentHydra(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushColouredCreature(g, opp, "Pyromancer", []string{"R"})
	hydra := spentHydra(g, me, 2)
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(src, hydra, 1) })
	if damageOn(g, hydra) != 0 || plusOnesOn(g, hydra) != 1 {
		t.Fatalf("damage %d (want 0), counters %d (want 1)", damageOn(g, hydra), plusOnesOn(g, hydra))
	}
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(src, hydra, 3) })
	if damageOn(g, hydra) != 2 || plusOnesOn(g, hydra) != 0 {
		t.Fatalf("damage %d (want 2), counters %d (want 0): one counter, the rest dealt", damageOn(g, hydra), plusOnesOn(g, hydra))
	}
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(src, hydra, 1) })
	if damageOn(g, hydra) != 3 {
		t.Fatalf("damage %d, want 3: with no counter nothing is prevented", damageOn(g, hydra))
	}
}

// The static protects only its own permanent.
func TestSpentBudgetProtectsOnlyItsOwnPermanent(t *testing.T) {
	stubSpentHydra(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushColouredCreature(g, opp, "Pyromancer", []string{"R"})
	hydra := spentHydra(g, me, 2)
	bear := pushToughCreature(g, me, "Bear")
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(src, bear, 2) })
	if damageOn(g, bear) != 2 || plusOnesOn(g, hydra) != 2 {
		t.Fatalf("bear %d damage (want 2), hydra counters %d (want 2)", damageOn(g, bear), plusOnesOn(g, hydra))
	}
}

// CR 615.7: two sources' damage at once that the counters can't cover is
// divided by the permanent's controller, one budget for both sources (not
// one per source, as Cover of Winter's), and a table waiting on the
// division is a restore point.
func TestCR6157SpentBudgetIsDividedAcrossSourcesByTheController(t *testing.T) {
	stubSpentHydra(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := pushColouredCreature(g, opp, "Pyromancer", []string{"R"})
	b := pushColouredCreature(g, opp, "Shocker", []string{"R"})
	hydra := spentHydra(g, me, 3)
	g.WithWriteLock(func() {
		err := g.DamageInstanceForEffect(func() error {
			for _, src := range []uuid.UUID{a, b} {
				if err := g.DealDamageToCreatureForEffect(src, hydra, 2); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
	c := openDivideShield(g)
	if c == nil || c.Chooser != me.ID || c.DivideShield.Charge != 3 || len(c.DivideShield.Entries) != 2 {
		t.Fatalf("prompt %+v, want me dividing 3 between the two sources", c)
	}
	if damageOn(g, hydra) != 0 {
		t.Fatal("damage was dealt before the division")
	}
	g = strictRestore(t, g)
	me = g.Seats[0]
	c = openDivideShield(g)
	if c == nil {
		t.Fatal("the division was lost on restore")
	}
	if err := g.ResolveDivideShield(c.ID, me.ID, shareFor(c, map[uuid.UUID]int{a: 1, b: 1})); err == nil {
		t.Fatal("a division short of the counters was accepted")
	}
	if err := g.ResolveDivideShield(c.ID, me.ID, shareFor(c, map[uuid.UUID]int{a: 1, b: 2})); err != nil {
		t.Fatal(err)
	}
	if damageOn(g, hydra) != 1 || plusOnesOn(g, hydra) != 0 {
		t.Fatalf("damage %d (want 1), counters %d (want 0)", damageOn(g, hydra), plusOnesOn(g, hydra))
	}
}

// When the counters cover every source's damage, nothing is asked.
func TestSpentBudgetIsNotDividedWhenTheCountersCoverIt(t *testing.T) {
	stubSpentHydra(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := pushColouredCreature(g, opp, "Pyromancer", []string{"R"})
	b := pushColouredCreature(g, opp, "Shocker", []string{"R"})
	hydra := spentHydra(g, me, 3)
	g.WithWriteLock(func() {
		_ = g.DamageInstanceForEffect(func() error {
			_ = g.DealDamageToCreatureForEffect(a, hydra, 1)
			return g.DealDamageToCreatureForEffect(b, hydra, 1)
		})
	})
	if openDivideShield(g) != nil {
		t.Fatal("asked to divide counters that cover all the damage")
	}
	if damageOn(g, hydra) != 0 || plusOnesOn(g, hydra) != 1 {
		t.Fatalf("damage %d (want 0), counters %d (want 1)", damageOn(g, hydra), plusOnesOn(g, hydra))
	}
}

// CR 615.12: damage that can't be prevented is dealt in full, and like a
// shield the counters are not reduced by it.
func TestCR61512SpentBudgetRemovesNoCounterForUnpreventableDamage(t *testing.T) {
	stubSpentHydra(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushColouredCreature(g, opp, "Pyromancer", []string{"R"})
	hydra := spentHydra(g, me, 2)
	g.WithWriteLock(func() {
		g.DamageCantBePreventedThisTurnForEffect(uuid.Nil, "Skullcrack")
		_ = g.DealDamageToCreatureForEffect(src, hydra, 2)
	})
	if damageOn(g, hydra) != 2 || plusOnesOn(g, hydra) != 2 {
		t.Fatalf("damage %d (want 2), counters %d (want 2)", damageOn(g, hydra), plusOnesOn(g, hydra))
	}
}
