package game

import (
	"testing"

	"github.com/google/uuid"
)

// mana_random_test.go — S8-06 (#6479): a mana ability's die is rolled
// settled (DiceRoll.Settle), so it never waits on a question.
func TestSettledDieInAManaAbilityAsksNothing(t *testing.T) {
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
		if err := g.RollDiceThenForEffect(DiceRoll{Player: p.ID, Sides: 6, N: 1, Settle: true}); err != nil {
			t.Fatalf("roll: %v", err)
		}
	})
	if diceIgnorePrompt(g) != nil {
		t.Fatal("a settled roll asked a question")
	}
	if got := diceRollEvents(g, from); len(got) != 1 {
		t.Fatalf("announced %v, want the one die the instruction rolls", got)
	}
}
