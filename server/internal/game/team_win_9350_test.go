package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_win_9350_test.go: #9350, a win by a card is the whole team's.

// CR 810.8a: "If either player on a team wins the game, the entire team
// wins the game." The event the log reads names the same seats.
func TestTwoHeadedGiantCardWinIsTheTeams(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	src := uuid.New()
	g.WithWriteLock(func() {
		if ended, err := g.WinTheGameForEffect(g.Seats[1].ID, src); !ended || err != nil {
			t.Fatalf("ended %v, err %v", ended, err)
		}
	})
	want := GameOutcome{Kind: OutcomeWin, WinnerSeats: 0b0011, Cause: OutcomeCauseEffect, Source: src}
	if g.State != StateEnded || g.Outcome == nil || *g.Outcome != want {
		t.Fatalf("state %s, outcome %+v, want %+v", g.State, g.Outcome, want)
	}
	last := g.Events[len(g.Events)-1]
	if last.Kind != EventGameOver || !slices.Equal(last.Seats, []int{0, 1}) {
		t.Errorf("last event %s seats %v, want game_over for seats 0 and 1", last.Kind, last.Seats)
	}
}

// CR 810.8a: a "can't win" on either teammate stops the team, whichever of
// them the card belongs to, and it is one prevented win.
func TestTwoHeadedGiantCantWinStopsTheTeamsCardWin(t *testing.T) {
	for _, gated := range []int{0, 1} {
		g := newTwoHeadedGiantGame(t)
		g.WithWriteLock(func() {
			g.GrantGameEndGateForEffect(g.Seats[gated].ID, GameEndGate{Scope: GateYou, CantWin: true},
				"Gate", uuid.New(), g.UntilEndOfTurnDuration())
			before := len(g.Events)
			if ended, err := g.WinTheGameForEffect(g.Seats[0].ID, uuid.New()); ended || err != nil {
				t.Errorf("gate on seat %d: ended %v, err %v", gated, ended, err)
			}
			n := 0
			for _, ev := range g.Events[before:] {
				if ev.Kind == EventWinPrevented {
					n++
				}
			}
			if n != 1 {
				t.Errorf("gate on seat %d: %d prevented wins, want 1", gated, n)
			}
		})
		if g.State != StateActive {
			t.Errorf("gate on seat %d: state %s, want the game to go on", gated, g.State)
		}
	}
}

// Several winners at once: every player wins, so both teams do; with one
// team gated, the other team wins together.
func TestTwoHeadedGiantEveryPlayerWins(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() { g.EveryPlayerWinsTheGameForEffect(uuid.New()) })
	if got := g.Outcome.WinnerSeatList(); !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Errorf("winners %v, want all four", got)
	}
	g = newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		g.GrantGameEndGateForEffect(g.Seats[2].ID, GameEndGate{Scope: GateYou, CantWin: true},
			"Gate", uuid.New(), g.UntilEndOfTurnDuration())
		g.EveryPlayerWinsTheGameForEffect(uuid.New())
	})
	if got := g.Outcome.WinnerSeatList(); !slices.Equal(got, []int{0, 1}) {
		t.Errorf("winners %v, want seats 0 and 1", got)
	}
}

// CR 801.14, 809.5b, 104.2c: at an Emperor table a card's win makes the
// opponents in range lose. When that takes out the last opposing emperor,
// every player on the winner's team wins, a general who had already lost
// included.
func TestEmperorCardWinIsTheTeams(t *testing.T) {
	g := newEmperorGame(t)
	for _, s := range []int{0, 3} { // so the general on seat 2 sits beside the emperor on seat 4
		if err := g.Concede(g.Seats[s].ID); err != nil {
			t.Fatal(err)
		}
	}
	g.WithWriteLock(func() {
		g.noteInfluenceSeatsLocked() // a new turn began (CR 801.2c)
		if _, err := g.WinTheGameForEffect(g.Seats[2].ID, uuid.New()); err != nil {
			t.Fatal(err)
		}
		g.runStateChecksLocked()
	})
	if g.State != StateEnded || g.Outcome == nil {
		t.Fatalf("state %s, want ended", g.State)
	}
	if got := g.Outcome.WinnerSeatList(); !slices.Equal(got, []int{0, 1, 2}) {
		t.Errorf("winners %v, want the whole team, seats 0, 1 and 2", got)
	}
}

// CR 801.14 for "every player wins": each player in range of the effect's
// controller makes their own opponents in range lose, so an Emperor game
// does not end with both teams its winners.
func TestEmperorEveryPlayerWinsIsRanged(t *testing.T) {
	g := newEmperorGame(t)
	var src uuid.UUID
	g.WithWriteLock(func() { src = pushReadyAttackerForTest(g, g.Seats[1].ID, "Princess", 2) })
	resolvingAs(g, g.Seats[1].ID, func() { g.EveryPlayerWinsTheGameForEffect(src) })
	g.WithWriteLock(func() { g.runStateChecksLocked() })
	for s, want := range []bool{true, false, true, true, false, true} {
		if g.Seats[s].Eliminated != want {
			t.Errorf("seat %d eliminated %v, want %v", s, g.Seats[s].Eliminated, want)
		}
	}
	if g.State != StateActive {
		t.Errorf("state %s, want the two emperors to play on", g.State)
	}
}
