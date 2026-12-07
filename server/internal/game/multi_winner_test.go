package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// multi_winner_test.go — S8-16 (#6479): a game several players win at
// once. Everypony wins (Princess Twilight Sparkle) and Team-Up!'s
// neighbours rule, the can't-win gate on each winner, and the outcome
// carried through Clone, the snapshot and a best-of-three's count.

func TestEveryPlayerWinsEndsWithEverySeatStillInTheGame(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	src := uuid.New()
	if err := g.Concede(g.Seats[3].ID); err != nil {
		t.Fatal(err)
	}
	var ended bool
	g.WithWriteLock(func() { ended = g.EveryPlayerWinsTheGameForEffect(src) })
	if !ended || g.State != StateEnded {
		t.Fatalf("ended=%v state=%s", ended, g.State)
	}
	want := GameOutcome{Kind: OutcomeWin, WinnerSeats: 0b0111, Cause: OutcomeCauseEffect, Source: src}
	if *g.Outcome != want {
		t.Fatalf("outcome %+v, want %+v", *g.Outcome, want)
	}
	if got := g.Outcome.WinnerSeatList(); len(got) != 3 || got[0] != 0 || got[2] != 2 {
		t.Errorf("WinnerSeatList %v", got)
	}
	if _, ok := g.WinnerSeat(); ok {
		t.Errorf("WinnerSeat names one winner of a shared win")
	}
	if g.OutcomeKind() != OutcomeWin {
		t.Errorf("OutcomeKind %q", g.OutcomeKind())
	}
	ev, ok := lastEvent(g, EventGameOver)
	if !ok || len(ev.Seats) != 3 || ev.Actor != uuid.Nil {
		t.Errorf("game_over event %+v", ev)
	}
}

func TestEveryPlayerWinsSkipsAPlayerWhoCantWin(t *testing.T) {
	withCatalogGameEndGates(t)
	g := newFourPlayerActiveGame(t)
	// Seat 1's Platinum Angel: its opponents can't win.
	seedGatePermanent(g, g.Seats[1], testAngelOracle, "Test Platinum Angel")
	src := uuid.New()
	g.WithWriteLock(func() { g.EveryPlayerWinsTheGameForEffect(src) })
	if g.State != StateEnded {
		t.Fatalf("state %s", g.State)
	}
	// Only the Angel's controller wins: one winner, an ordinary effect win.
	want := GameOutcome{Kind: OutcomeWin, Winner: g.Seats[1].ID, Cause: OutcomeCauseEffect, Source: src}
	if *g.Outcome != want {
		t.Fatalf("outcome %+v, want %+v", *g.Outcome, want)
	}
	if n := countEvents(g, EventWinPrevented); n != 3 {
		t.Errorf("%d win_prevented events, want 3", n)
	}
}

func TestNeighboursOutWinEndsWithBothOppositeSeats(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	src := uuid.New()
	g.WithWriteLock(func() {
		if g.EnableNeighboursOutWinForEffect(src) {
			t.Fatalf("the game ended with every seat still in it")
		}
	})
	if !g.NeighboursOutWinForEffect() {
		t.Fatal("rule not in force")
	}
	// Seat 1 leaves: seats 0 and 2 have one neighbour out each.
	if err := g.Concede(g.Seats[1].ID); err != nil {
		t.Fatal(err)
	}
	if g.State != StateActive {
		t.Fatalf("ended after one departure: %+v", g.Outcome)
	}
	// Seat 3 leaves: both neighbours of seats 0 and 2 are out.
	if err := g.Concede(g.Seats[3].ID); err != nil {
		t.Fatal(err)
	}
	want := GameOutcome{Kind: OutcomeWin, WinnerSeats: 0b0101, Cause: OutcomeCauseEffect, Source: src}
	if g.State != StateEnded || g.Outcome == nil || *g.Outcome != want {
		t.Fatalf("state %s outcome %+v, want %+v", g.State, g.Outcome, want)
	}
}

func TestNeighboursOutWinIsReadWhenEncountered(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	for _, i := range []int{1, 3} {
		if err := g.Concede(g.Seats[i].ID); err != nil {
			t.Fatal(err)
		}
	}
	if g.State != StateActive {
		t.Fatalf("two seats left should not end the game: %+v", g.Outcome)
	}
	src := uuid.New()
	var ended bool
	g.WithWriteLock(func() { ended = g.EnableNeighboursOutWinForEffect(src) })
	if !ended || g.Outcome.WinnerSeats != 0b0101 {
		t.Fatalf("ended=%v outcome %+v", ended, g.Outcome)
	}
}

func TestNeighboursOutWinWithoutTheRuleIsNothing(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	for _, i := range []int{1, 3} {
		if err := g.Concede(g.Seats[i].ID); err != nil {
			t.Fatal(err)
		}
	}
	if g.State != StateActive {
		t.Fatalf("ended without Team-Up!: %+v", g.Outcome)
	}
}

func TestNeighboursOutWinSurvivesCloneAndSnapshot(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	src := uuid.New()
	g.WithWriteLock(func() { g.EnableNeighboursOutWinForEffect(src) })
	if c := g.Clone(); c.NeighboursOutWinSource != src {
		t.Errorf("clone lost the rule")
	}
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	restored, err := snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	if restored.NeighboursOutWinSource != src {
		t.Fatalf("restore lost the rule")
	}
	g.WithWriteLock(func() { g.EveryPlayerWinsTheGameForEffect(src) })
	want := *g.Outcome
	raw, err = json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	snap = GameSnapshot{}
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	restored, err = snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	if restored.Outcome == nil || *restored.Outcome != want {
		t.Errorf("restored outcome %+v, want %+v", restored.Outcome, want)
	}
}

func TestMatchCountsASharedWinForEachWinner(t *testing.T) {
	g := newActiveGameWithSeats(t, 2)
	a, b := g.Seats[0], g.Seats[1]
	g.Match = &Match{BestOf: 3, Games: []MatchGame{
		{Kind: OutcomeWin, Winner: a.ID},
		{Kind: OutcomeWin, Winner: b.ID},
		{Kind: OutcomeWin, WinnerSeats: 0b11},
	}}
	g.WithWriteLock(func() {
		if w := g.matchWinsLocked(a); w != 2 {
			t.Errorf("seat 0 wins %d, want 2", w)
		}
		winner, over := g.matchDecidedLocked()
		if !over || winner != uuid.Nil {
			t.Errorf("decided=%v winner=%v; two players at the winning count is a tie", over, winner)
		}
	})
}
