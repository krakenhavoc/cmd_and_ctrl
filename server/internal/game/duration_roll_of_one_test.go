package game

import "testing"

// duration_roll_of_one_test.go — #6479 S8-04: UntilEndOfTurnOrRollOfOne
// (Drop Tower's "until end of turn, or until any player rolls a 1").

func TestUntilEndOfTurnOrRollOfOneKeepsItsPersistedInt(t *testing.T) {
	if int(UntilEndOfTurnOrRollOfOne) != 18 || !UntilEndOfTurnOrRollOfOne.Known() || (UntilEndOfTurnOrRollOfOne + 1).Known() {
		t.Errorf("UntilEndOfTurnOrRollOfOne = %d; want 18 and the last known kind", UntilEndOfTurnOrRollOfOne)
	}
	if UntilEndOfTurnOrRollOfOne.String() == "unknown duration" {
		t.Error("UntilEndOfTurnOrRollOfOne has no words")
	}
}

// Any player's roll other than a 1 leaves the effect; the first 1 any player
// rolls ends it, and the planar die never does.
func TestUntilEndOfTurnOrRollOfOneEndsOnAnyPlayersOne(t *testing.T) {
	g := newActiveGame(t)
	bear := pushScopedTestCreature(g, g.Seats[0].ID, 2, 2)
	var d Duration
	g.WithWriteLock(func() { d = g.UntilEndOfTurnOrRollOfOneDuration() })
	if p := d.Problem(); p != "" {
		t.Fatalf("duration %+v: %s", d, p)
	}
	registerDurationMarker(g, bear, d, "Drop Tower")
	g = restoreStrictForTest(t, g)
	them := g.Seats[1]
	for i := 0; i < 20; i++ {
		g.WithWriteLock(func() {
			if err := g.RollDiceThenForEffect(DiceRoll{Player: them.ID, Sides: 6, N: 1, Planar: true}); err != nil {
				t.Fatalf("planar roll: %v", err)
			}
		})
	}
	if liveOfKind(g, UntilEndOfTurnOrRollOfOne) != 1 {
		t.Fatal("the planar die ended the effect")
	}
	ended := false
	for i := 0; i < 200 && !ended; i++ {
		from := len(g.Events)
		g.WithWriteLock(func() {
			if err := g.RollDiceThenForEffect(DiceRoll{Player: them.ID, Sides: 6, N: 1}); err != nil {
				t.Fatalf("roll: %v", err)
			}
		})
		one := false
		for _, ev := range diceRollEventsFull(g, from) {
			one = one || ev.RollResult() == 1
		}
		live := liveOfKind(g, UntilEndOfTurnOrRollOfOne)
		if one && live != 0 {
			t.Fatal("a 1 did not end the effect")
		}
		if !one && live != 1 {
			t.Fatal("a roll other than 1 ended the effect")
		}
		ended = one
	}
	if !ended {
		t.Fatal("two hundred d6 and no 1")
	}
}

// With no roll of 1, the cleanup step ends it as it ends "until end of turn".
func TestUntilEndOfTurnOrRollOfOneEndsAtCleanup(t *testing.T) {
	g := newActiveGame(t)
	bear := pushScopedTestCreature(g, g.Seats[0].ID, 2, 2)
	var d Duration
	g.WithWriteLock(func() { d = g.UntilEndOfTurnOrRollOfOneDuration() })
	registerDurationMarker(g, bear, d, "Drop Tower")
	advanceOneTurn(t, g)
	if liveOfKind(g, UntilEndOfTurnOrRollOfOne) != 0 {
		t.Error("the effect outlived its turn")
	}
}
