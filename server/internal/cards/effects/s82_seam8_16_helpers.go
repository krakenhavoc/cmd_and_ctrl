package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_16_helpers.go — S8-16 (#6479): the catalog's side of a game
// more than one player wins at once (game/multi_winner.go).

// EveryPlayerWinsTheGame is "everypony wins the game" (Princess Twilight
// Sparkle): CR 104.2b for every player still in the game at once. A
// player a "can't win the game" gate stops doesn't win; the rest do, and
// the game ends (CR 104.1). Returns game.ErrStopResolution once the game
// has ended, as WinTheGame does.
func EveryPlayerWinsTheGame(ctx *Context) error {
	ctx.Game.EveryPlayerWinsTheGameForEffect(ctx.Source())
	if ctx.Game.State != game.StateActive {
		return game.ErrStopResolution
	}
	return nil
}

// NeighboursOutWinForTheRestOfTheGame is Team-Up!'s "for the rest of the
// game, each player wins the game if the players to their left and right
// are eliminated": the rule goes on the game, which reads it at once and
// after every departure. Returns game.ErrStopResolution if it ended the
// game at once.
func NeighboursOutWinForTheRestOfTheGame(ctx *Context) error {
	if ctx.Game.EnableNeighboursOutWinForEffect(ctx.Source()) {
		return game.ErrStopResolution
	}
	return nil
}
