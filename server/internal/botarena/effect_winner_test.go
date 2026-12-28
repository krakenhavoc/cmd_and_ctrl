package botarena

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// effect_winner_test.go — #8316: resultWinners reads the engine's
// outcome, not only the last seat standing.

func fourPlayers(out ...int) []*game.Player {
	ps := make([]*game.Player, 4)
	for i := range ps {
		ps[i] = &game.Player{ID: uuid.New(), Seat: i, Eliminated: slices.Contains(out, i)}
	}
	return ps
}

func TestResultWinners(t *testing.T) {
	ps := fourPlayers()
	for _, tc := range []struct {
		name   string
		seats  []*game.Player
		out    *game.GameOutcome
		winner int
		shared []int
	}{
		{"last standing", fourPlayers(0, 1, 3), &game.GameOutcome{Kind: game.OutcomeWin, Cause: game.OutcomeCauseLastStanding}, 2, nil},
		// Thassa's Oracle with three opponents still in the game.
		{"one effect winner", ps, &game.GameOutcome{Kind: game.OutcomeWin, Winner: ps[1].ID, Cause: game.OutcomeCauseEffect}, 1, nil},
		// data97's 9797201: Team-Up! with seats 0 and 2 out.
		{"two winners", fourPlayers(0, 2), &game.GameOutcome{Kind: game.OutcomeWin, WinnerSeats: 1<<1 | 1<<3, Cause: game.OutcomeCauseEffect}, -1, []int{1, 3}},
		// An Emperor team wins with a player who was already out (#9350).
		{"one left, the team's win", fourPlayers(0, 2, 3), &game.GameOutcome{Kind: game.OutcomeWin, WinnerSeats: 1<<0 | 1<<1, Cause: game.OutcomeCauseLastStanding}, -1, []int{0, 1}},
		{"draw", fourPlayers(0, 1), &game.GameOutcome{Kind: game.OutcomeDraw, Cause: game.OutcomeCauseAllLost}, -1, nil},
		{"no result (turn budget)", fourPlayers(3), nil, -1, nil},
	} {
		w, shared := resultWinners(tc.seats, tc.out)
		if w != tc.winner || !slices.Equal(shared, tc.shared) {
			t.Errorf("%s: got winner %d, shared %v; want %d, %v", tc.name, w, shared, tc.winner, tc.shared)
		}
	}
}

func TestWinnerLabelNamesSharedWinners(t *testing.T) {
	r := GameResult{Winner: -1, Winners: []int{1, 3}, Seats: []SeatResult{
		{Spec: SeatSpec{Name: "a"}, Position: 0}, {Spec: SeatSpec{Name: "b"}, Position: 1},
		{Spec: SeatSpec{Name: "c"}, Position: 2}, {Spec: SeatSpec{Name: "d"}, Position: 3},
	}}
	if got := r.WinnerLabel(); got != "b + d" {
		t.Errorf("WinnerLabel = %q, want %q", got, "b + d")
	}
}
