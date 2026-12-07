package game

import (
	"testing"

	"github.com/google/uuid"
)

// entry_roll_test.go — S8-05 (#6479): a roll that must not pause
// (DiceRoll.Settle), and the entry roll's results on an entry event.

// A settled roll with Squid Fire Knight's shield on the roller asks
// nothing: the shield's die is rolled and is the one ignored.
func TestSettledRollAsksNothingAndIgnoresTheAddedDie(t *testing.T) {
	g := newActiveGame(t)
	p, q := g.Seats[0], g.Seats[1]
	g.SetRNGKeyForTest(testRNGKey())
	var ok bool
	g.WithWriteLock(func() { ok = g.RollExtraDieNextTimeForEffect(uuid.New(), q.ID, p.ID, "Squid Fire Knight") })
	if !ok {
		t.Fatal("the shield was not registered")
	}
	from := len(g.Events)
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(DiceRoll{Player: p.ID, Sides: 6, N: 2, Settle: true}); err != nil {
			t.Fatalf("roll: %v", err)
		}
	})
	if diceIgnorePrompt(g) != nil {
		t.Fatal("a settled roll asked a question")
	}
	if got := diceRollEvents(g, from); len(got) != 2 {
		t.Fatalf("announced %v, want the two dice the instruction rolls", got)
	}
}

// The results land on the entry: counters total the dice plus the clause's
// own addition, and the base size reads the first two in order.
func TestApplyEntryRollResults(t *testing.T) {
	ev := &ReplacementEvent{Kind: RepEventMove, NewZone: ZoneBattlefield}
	applyEntryRollResults(ev, &EntryRoll{Sides: 4, N: 1, Counters: CounterLoyalty, Plus: 1}, []int{3})
	if ev.EntersWithCounters[CounterLoyalty] != 4 {
		t.Errorf("loyalty %d, want 4", ev.EntersWithCounters[CounterLoyalty])
	}
	ev = &ReplacementEvent{Kind: RepEventMove, NewZone: ZoneBattlefield}
	applyEntryRollResults(ev, &EntryRoll{Sides: 6, N: 2, BasePT: true}, []int{5, 2})
	if !ev.EntersWithBasePT || ev.EntersBasePower != 5 || ev.EntersBaseToughness != 2 {
		t.Errorf("base %v %d/%d, want 5/2", ev.EntersWithBasePT, ev.EntersBasePower, ev.EntersBaseToughness)
	}
}
