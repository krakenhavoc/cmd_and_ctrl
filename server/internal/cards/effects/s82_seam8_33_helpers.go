package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_33_helpers.go — S82 GAP8 seam S8-33, one-offs: choices,
// searches and zone moves (#6479). The shared pieces the bucket's cards read;
// each card's own piece is in its file.

// ChooseTwoOptions is every answer to "choose two of <words>": each pair of
// two different words in printed order, joined by game.ChosenOptionSeparator,
// for ChooseOptionAsEnters and the game.ChosenOptionAmong gate (Ano'thr,
// Equipment Commander).
func ChooseTwoOptions(words ...string) []string {
	var out []string
	for i := range words {
		for j := i + 1; j < len(words); j++ {
			out = append(out, words[i]+game.ChosenOptionSeparator+words[j])
		}
	}
	return out
}

// SacrificeAtNextEndStep schedules "sacrifice <it> at the beginning of the
// next end step" for the permanent `id` as the object it is now (CR 603.7c):
// a permanent that left and came back is not sacrificed. Its controller then
// sacrifices it.
func SacrificeAtNextEndStep(ctx *Context, id uuid.UUID, label string) error {
	return oldB835SacrificeAtNextEndStep(ctx, id, label)
}

// MostGamesWonToday is "one player has won more Magic games that day than
// any other player" (Ghazbán Ogress): among the players still in the game,
// the one whose games won today (UTC, game.GamesWonOnLocked, from C2's own
// history as the table started plus this table's match) is greater than
// every other player's. A tie for the most, or nobody with a win, names
// nobody. Caller holds the game lock, as a trigger and its resolution do.
func MostGamesWonToday(g *game.Game) uuid.UUID {
	day := game.Today()
	best, bestN, tied := uuid.Nil, 0, false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		switch n := g.GamesWonOnLocked(p.ID, day); {
		case n > bestN:
			best, bestN, tied = p.ID, n, false
		case n == bestN:
			tied = true
		}
	}
	if tied || bestN == 0 {
		return uuid.Nil
	}
	return best
}
