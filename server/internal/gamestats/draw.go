package gamestats

// draw.go is who a drawn result was a draw for (#9373).
//
// A match (ADR 0222 §3) has one result, the table's, so its last game's
// eliminations say nothing about it. In an ordinary game that everyone
// lost, CR 104.4a draws it for the players who were still in it when they
// all lost at once; anyone out earlier had already lost.

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// matchPlaceAndResult fills Result and Place from a match's result: the
// winner is first and the other player second, or both drew and share
// first.
func matchPlaceAndResult(seats []Seat, outcome string, winners []int) {
	for i := range seats {
		s := &seats[i]
		switch {
		case outcome == game.OutcomeDraw:
			s.Result, s.Place = ResultDraw, ptr(1)
		case outcome != game.OutcomeWin || len(winners) == 0:
			s.Result = ResultNone
		case contains(winners, s.Seat):
			s.Result, s.Place = ResultWin, ptr(1)
		default:
			s.Result, s.Place = ResultLoss, ptr(2)
		}
	}
}

// drewSeats is the seats that are out of a drawn game and drew it: the
// ones the game was a draw for as they left (game.LeftInADraw) and, when
// nobody is left standing, the ones who went out together at the end.
// eliminated is every seat that is out, in the order they left.
//
// Two seats went out together when they left in one commit, by the
// replay's frames, and in one event batch, by the log. An old log has no
// batches and a game may have no replay, so each test is made only when
// both seats have what it reads. With neither, one turn is one moment,
// and a seat whose line the log lost counts as together: a record that
// can't tell never makes a loss of a draw.
func drewSeats(players []protocol.PlayerView, eliminated []int, exits []exit, gone *departures) map[int]bool {
	drew := map[int]bool{}
	left := make(map[int]exit, len(exits))
	for _, e := range exits {
		left[e.seat] = e
		if e.cause == string(game.LeftInADraw) {
			drew[e.seat] = true
		}
	}
	if len(eliminated) < len(players) {
		return drew // the draw is for whoever is still standing
	}
	together := func(a, b int) bool {
		fa, okA := gone.left[a]
		fb, okB := gone.left[b]
		frames := okA && okB
		if frames && fa != fb {
			return false
		}
		xa, okA := left[a]
		xb, okB := left[b]
		switch {
		case okA && okB && xa.batch != 0 && xb.batch != 0:
			return xa.batch == xb.batch
		case !frames && okA && okB:
			return xa.turn == xb.turn
		}
		return true
	}
	team := make(map[int]int, len(players))
	for _, p := range players {
		team[p.Seat] = p.Team
	}
	sides := func(seats map[int]bool) int {
		found := map[[2]int]bool{}
		for s := range seats {
			if t := team[s]; t != 0 {
				found[[2]int{1, t}] = true
			} else {
				found[[2]int{0, s}] = true
			}
		}
		return len(found)
	}
	// One side alone at the end would have won, so there are at least two:
	// a player an effect made lose leaves during the resolution, and the
	// others at the state-based check after it.
	last := map[int]bool{}
	for i := len(eliminated) - 1; i >= 0 && sides(last) < 2; i-- {
		if last[eliminated[i]] {
			continue
		}
		for _, s := range eliminated[:i+1] {
			if together(s, eliminated[i]) {
				last[s] = true
			}
		}
	}
	// A concession is a loss of its own, even when the others lose at the
	// check right after it.
	stayed := map[int]bool{}
	for s := range last {
		if left[s].cause != string(game.LossConcede) {
			stayed[s] = true
		}
	}
	if sides(stayed) >= 2 {
		last = stayed
	}
	for s := range last {
		drew[s] = true
	}
	return drew
}
