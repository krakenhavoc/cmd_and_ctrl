package game

import (
	"testing"

	"github.com/google/uuid"
)

// team_turn_changes_test.go: CR 805.8 at a Two-Headed Giant table (ADR
// 0248 §7), checked against the pinned CR (2026-09-25): an extra turn, a
// skipped turn and a skipped step given to one player are their team's,
// and one effect that reaches both teammates gives the team one.
// newTwoHeadedGiantGame starts on seat 0, so team 1 is seats 0 (primary)
// and 1, team 2 seats 2 (primary) and 3.

// CR 805.8: "If an effect gives a player an extra turn ..., that player's
// team takes the extra turn." Seat 1, not its team's primary player, is
// given one: the team takes it on its primary seat, so Turn.ActiveSeat
// stays the team's primary player and both teammates begin it.
func TestCR8058AnExtraTurnGivenToATeammateIsTheTeams(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("setup: first turn on seat %d, want 0", g.Turn.ActiveSeat)
	}
	g.WithWriteLock(func() {
		if refs := g.TakeExtraTurnsForEffect(g.Seats[1].ID, uuid.New(), 1); len(refs) != 1 {
			t.Fatalf("the teammate's extra turn was not queued: %v", refs)
		}
	})
	if next, ok := g.NextTurnSeat(); !ok || next != 0 {
		t.Errorf("NextTurnSeat = %d, %v; want the team's primary seat 0", next, ok)
	}
	passTurnT(t, g)
	if !g.Turn.Extra || g.Turn.ActiveSeat != 0 {
		t.Fatalf("after the turn: extra %v on seat %d, want team 1's extra turn on seat 0", g.Turn.Extra, g.Turn.ActiveSeat)
	}
	for _, seat := range []int{0, 1} {
		if n := g.Seats[seat].ExtraTurnsBegun; n != 1 {
			t.Errorf("seat %d has begun %d extra turns, want 1 (its team's)", seat, n)
		}
	}
	passTurnT(t, g)
	if g.Turn.Extra || g.Turn.ActiveSeat != 2 {
		t.Errorf("after the extra turn: extra %v on seat %d, want team 2's turn on seat 2", g.Turn.Extra, g.Turn.ActiveSeat)
	}
}

// CR 805.8: "If an effect causes a player to skip a step, phase, or
// turn, that player's team does so." Seat 3 is to skip its next turn:
// team 2's next turn is skipped, and team 1 goes again. Then seat 3 is to
// skip its next draw step: team 2's next draw step is skipped, so neither
// of its players draws.
func TestCR8058ASkipGivenToATeammateIsTheTeams(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		if !g.SkipNextTurnsForEffect(g.Seats[3].ID, uuid.New(), 1, "skip your next turn") {
			t.Fatal("the skip was not recorded")
		}
	})
	if next, ok := g.NextTurnSeat(); !ok || next != 0 {
		t.Errorf("NextTurnSeat = %d, %v; want seat 0 (team 2 skips its turn)", next, ok)
	}
	passTurnT(t, g)
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("after team 1's turn, seat %d is active; team 2's turn should have been skipped", g.Turn.ActiveSeat)
	}
	if n := g.TurnSkipsFor(g.Seats[3].ID); n != 0 {
		t.Errorf("seat 3 still owes %d skips after its team's turn was skipped", n)
	}

	g.WithWriteLock(func() {
		if !g.SkipNextStepForEffect(g.Seats[3].ID, StepDraw, uuid.New(), "skip your next draw step") {
			t.Fatal("the step skip was not recorded")
		}
	})
	hands := []int{g.Seats[2].Hand.Size(), g.Seats[3].Hand.Size()}
	advanceToStepOfSeat(t, g, 2, StepPrecombatMain)
	if got := []int{g.Seats[2].Hand.Size(), g.Seats[3].Hand.Size()}; !equalInts(got, hands) {
		t.Errorf("team 2's hands went %v → %v; its draw step should have been skipped", hands, got)
	}
	g.WithWriteLock(func() {
		if n := g.NextStepSkipsForLocked(g.Seats[3].ID, StepDraw); n != 0 {
			t.Errorf("seat 3 still owes %d draw-step skips", n)
		}
	})
}

// CR 805.8: "If a single effect causes more than one player on the same
// team to add or skip the same step, phase, or turn, that team adds or
// skips only that step, phase, or turn." One effect reaching both players
// of a team writes one turn or one skip for the team; at a free-for-all
// table each player gets their own.
func TestCR8058OneEffectReachingBothTeammatesCountsOnce(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	team2 := []uuid.UUID{g.Seats[2].ID, g.Seats[3].ID}
	g.WithWriteLock(func() {
		if refs := g.TakeExtraTurnsForPlayersForEffect([]uuid.UUID{g.Seats[0].ID, g.Seats[1].ID}, uuid.New(), 1); len(refs) != 1 {
			t.Errorf("team 1 was given %d extra turns by one effect, want 1", len(refs))
		}
		g.SkipNextTurnsForPlayersForEffect(team2, uuid.New(), 1, "each opponent skips their next turn")
		if n := g.TurnSkipsForLocked(team2[0]) + g.TurnSkipsForLocked(team2[1]); n != 1 {
			t.Errorf("team 2 owes %d turn skips from one effect, want 1", n)
		}
		g.SkipNextStepForPlayersForEffect(team2, StepUntap, uuid.New(), "each opponent skips their next untap step")
		if n := g.NextStepSkipsForLocked(team2[0], StepUntap) + g.NextStepSkipsForLocked(team2[1], StepUntap); n != 1 {
			t.Errorf("team 2 owes %d untap-step skips from one effect, want 1", n)
		}
	})

	ffa := newFourPlayerActiveGame(t)
	ffa.WithWriteLock(func() {
		ids := []uuid.UUID{ffa.Seats[1].ID, ffa.Seats[2].ID, ffa.Seats[3].ID}
		if refs := ffa.TakeExtraTurnsForPlayersForEffect(ids, uuid.New(), 1); len(refs) != 3 {
			t.Errorf("free-for-all: %d extra turns for three players, want 3", len(refs))
		}
		ffa.SkipNextStepForPlayersForEffect(ids, StepUntap, uuid.New(), "each opponent skips their next untap step")
		for _, id := range ids {
			if n := ffa.NextStepSkipsForLocked(id, StepUntap); n != 1 {
				t.Errorf("free-for-all: a player owes %d untap-step skips, want 1", n)
			}
		}
	})
}
