package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// begin_game.go — "At the beginning of the game, …" (a vanguard's ability,
// S82 GAP7 f228, ADR 0232). The Comprehensive Rules have no such trigger;
// the card's own text is the rule, and the Vanguard avatars' rulings put
// it after the mulligans and before the first turn, as a trigger that
// uses the stack. game.EventBeginGame is emitted once a game as the
// mulligan window closes (game/mulligan_order.go).

// AtTheBeginningOfTheGame is the triggered ability "At the beginning of the
// game, <effect>" for the source's controller.
func AtTheBeginningOfTheGame(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventBeginGame, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true }, label, effect)
}
