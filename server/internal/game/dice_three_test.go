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

var (
	contestTestWinner uuid.UUID
	contestTestTold   = RegisterTail("test/s903-contest-winner", func(_ *Game, o TailOutcome) error {
		if len(o.IDs) == 1 {
			contestTestWinner = o.IDs[0]
		}
		return nil
	})
)

// The contest pauses on a player's dice question, survives a restore there,
// and goes on to tell the tail the lowest roller.
func TestRollEachPlayerForLowestPausesAndRestores(t *testing.T) {
	g := newActiveGame(t)
	roller, chooser := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	g.WithWriteLock(func() { g.RollExtraDieNextTimeForEffect(uuid.Nil, chooser.ID, roller.ID, "sticker") })
	contestTestWinner = uuid.Nil
	from := len(g.Events)
	g.WithWriteLock(func() {
		if err := g.RollEachPlayerForLowestForEffect(uuid.Nil, 6, KeyedTail{Ref: contestTestTold}); err != nil {
			t.Fatalf("contest: %v", err)
		}
	})
	c := diceIgnorePrompt(g)
	if c == nil || c.Chooser != chooser.ID {
		t.Fatalf("question %+v, want the sticker's chooser asked about the first roll", c)
	}
	_, g = roundTrip(t, g)
	c = diceIgnorePrompt(g)
	if c == nil {
		t.Fatal("the question did not survive the restore")
	}
	if err := g.ResolveOptionPick(c.ID, chooser.ID, 0); err != nil {
		t.Fatalf("answer: %v", err)
	}
	var rolls []Event
	g.ReadSnapshot(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == EventRollDie {
				rolls = append(rolls, ev)
			}
		}
	})
	if len(rolls) < len(g.Seats) || rolls[0].Actor != roller.ID {
		t.Fatalf("rolled %+v", rolls)
	}
	if contestTestWinner == uuid.Nil {
		t.Fatal("the tail was not told a winner")
	}
	// The winner's first-round die is the lowest of the first round.
	first := map[uuid.UUID]int{}
	for _, ev := range rolls[:len(g.Seats)] {
		first[ev.Actor] = ev.RollResult()
	}
	for who, v := range first {
		if v < first[contestTestWinner] {
			t.Fatalf("%s won with %d in the first round but %s rolled %d", contestTestWinner, first[contestTestWinner], who, v)
		}
	}
}
