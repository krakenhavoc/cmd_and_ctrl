package game

import (
	"testing"

	"github.com/google/uuid"
)

// dice_three_test.go — S9-03 (#6479): dice III's engine pieces.

// The Big Idea's replacement makes the first d6 of the next roll two d6
// drawn in order and totalled, is spent, and leaves another player's roll,
// a d20 and the planar die alone.
func TestRollTwoSummedTotalsTheFirstSixSidedDie(t *testing.T) {
	g := newActiveGame(t)
	p, q := g.Seats[0], g.Seats[1]
	g.SetRNGKeyForTest(testRNGKey())
	g.WithWriteLock(func() {
		if !g.RollTwoSummedNextTimeForEffect(uuid.Nil, p.ID, "idea") {
			t.Fatal("no record")
		}
	})
	for _, other := range []DiceRoll{
		{Player: q.ID, Sides: 6, N: 1},
		{Player: p.ID, Sides: 20, N: 1},
		{Player: p.ID, Sides: 6, N: 1, Planar: true},
	} {
		from := len(g.Events)
		g.WithWriteLock(func() {
			if err := g.RollDiceThenForEffect(other); err != nil {
				t.Fatalf("roll: %v", err)
			}
		})
		if got := diceRollEvents(g, from); len(got) != 1 || got[0] > other.Sides {
			t.Fatalf("%+v announced %v", other, got)
		}
	}
	control := g.Clone()
	var want []int
	control.WithWriteLock(func() { want, _ = control.RollDiceIgnoringLowestForEffect(RandomDraw{Player: p.ID}, 6, 3, 0) })
	from := len(g.Events)
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(DiceRoll{Player: p.ID, Sides: 6, N: 2}); err != nil {
			t.Fatalf("roll: %v", err)
		}
	})
	got := diceRollEvents(g, from)
	if len(want) != 3 || len(got) != 2 || got[0] != want[0]+want[1] || got[1] != want[2] {
		t.Fatalf("announced %v, want the total of %v's first two and its third", got, want)
	}
	from = len(g.Events)
	g.WithWriteLock(func() { _ = g.RollDiceThenForEffect(DiceRoll{Player: p.ID, Sides: 6, N: 1}) })
	if got := diceRollEvents(g, from); len(got) != 1 || got[0] > 6 {
		t.Fatalf("the record was not spent: %v", got)
	}
}

// Under a shield's "choose one of those rolls to ignore", the total is one
// roll: the question offers it as one, and a restore keeps the pair.
func TestRollTwoSummedIsOneRollUnderAnIgnoreQuestion(t *testing.T) {
	g := newActiveGame(t)
	roller, chooser := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		g.RollTwoSummedNextTimeForEffect(uuid.Nil, roller.ID, "idea")
		g.RollExtraDieNextTimeForEffect(uuid.Nil, chooser.ID, roller.ID, "sticker")
	})
	from := len(g.Events)
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(DiceRoll{Player: roller.ID, Sides: 6, N: 1}); err != nil {
			t.Fatalf("roll: %v", err)
		}
	})
	c := diceIgnorePrompt(g)
	if c == nil || len(c.PickOptions) != 2 {
		t.Fatalf("question %+v, want two rolls to choose from", c)
	}
	var pause *diceRollPause
	g.ReadSnapshot(func() {
		for _, pc := range g.PendingChoices {
			if pc != nil && pc.ID == c.ID {
				pause = pc.dice
			}
		}
	})
	if pause == nil || len(pause.Pairs) != 2 || !pause.Pairs[0] || pause.Pairs[1] || pause.Rolls[0] < 2 {
		t.Fatalf("pause %+v, want the first die a pair", pause)
	}
	restored := restoreDiceRollPause(snapshotDiceRollPause(pause))
	if len(restored.Pairs) != 2 || !restored.Pairs[0] || restored.Roll.Summed != 1 {
		t.Fatalf("restored %+v", restored)
	}
	total := pause.Rolls[0]
	if err := g.ResolveOptionPick(c.ID, chooser.ID, 1); err != nil {
		t.Fatalf("answer: %v", err)
	}
	if got := diceRollEvents(g, from); len(got) != 1 || got[0] != total {
		t.Fatalf("announced %v, want the kept total %d", got, total)
	}
}
