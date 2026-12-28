package botarena

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// effect_winner.go — #8316: a game won by an effect.
//
// The arena named a winner only when exactly one seat was left. A game
// an effect wins leaves the other players in it (CR 104.2b ends the game
// at once), so Thassa's Oracle at a four-seat table, Felidar Sovereign or
// Team-Up!'s two winners were all recorded as winner -1, and every tally
// read the game as a draw for every seat. The engine already records who
// won in Game.Outcome; resultWinners reads it.

// resultWinners is the winning position of an ended game and, when
// several players won it at once, every winning position. `seats` is
// g.Seats, in position order, and `out` g.Outcome; the caller holds the
// game's read lock.
//
// One seat left is the winner, unless the outcome names several: an
// Emperor team wins with its generals who were already out (CR 104.2c).
// Otherwise a win the outcome names for one player is that player's.
// Several winners keep winner -1, since no one contestant won, and are
// listed in shared.
func resultWinners(seats []*game.Player, out *game.GameOutcome) (winner int, shared []int) {
	live, alive := -1, 0
	for i, p := range seats {
		if !p.Eliminated {
			live, alive = i, alive+1
		}
	}
	if alive == 1 && (out == nil || len(out.WinnerSeatList()) == 0) {
		return live, nil
	}
	if out == nil || out.Kind != game.OutcomeWin {
		return -1, nil
	}
	if list := out.WinnerSeatList(); len(list) > 0 {
		for _, s := range list {
			for i, p := range seats {
				if p.Seat == s {
					shared = append(shared, i)
				}
			}
		}
		if len(shared) == 1 {
			return shared[0], nil
		}
		return -1, shared
	}
	for i, p := range seats {
		if p.ID == out.Winner {
			return i, nil
		}
	}
	return -1, nil
}

// sharedWinnerLabel is WinnerLabel for a game several players won: their
// labels joined with " + ", in position order.
func (r GameResult) sharedWinnerLabel() string {
	var names []string
	for _, w := range r.Winners {
		for _, s := range r.Seats {
			if s.Position == w {
				names = append(names, s.Spec.Label())
			}
		}
	}
	return strings.Join(names, " + ")
}
