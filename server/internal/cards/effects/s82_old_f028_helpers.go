package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// IncreaseEachDieYouRollBy is the static "Increase the result of each die you
// roll by N." (Squirrel-Powered Scheme; CR 614.1a, 706.2): a replacement on
// the dice roll's window (game.RepEventRollDice) for every roll its controller
// makes, added to the roll's modifier so "a natural 20" still reads the die
// and every result a card reads is the sum. A roll of the planar die is left
// alone (CR 706.7). `name` is the card, for the label.
func IncreaseEachDieYouRollBy(name string, n int) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventRollDie},
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			return ev.Kind == game.RepEventRollDice && !ev.RollPlanar && ev.RollCount > 0 && ev.RollPlayer == src.Controller
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.RollIncreaseEachResult(n)
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label:    name + ": increase the result of each die you roll",
		RowLabel: "Increase the result of each die you roll by " + NumberWord(n) + ".",
	}
}
