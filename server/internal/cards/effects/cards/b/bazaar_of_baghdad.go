package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bazaar of Baghdad — Land (Arabian Nights, S82 OLD batch 892, #5641):
//
//	"{T}: Draw two cards, then discard three cards."
//
// DrawThenDiscard: the discard prompt opens after both draws, so the drawn cards
// are legal discards; with fewer than three cards in hand the player discards
// them all.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "54022a10-c9f0-458d-a0ed-228843cd9a40",
		Name:         "Bazaar of Baghdad",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Draw two cards, then discard three cards.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DrawThenDiscard(g, item.Controller, item.SourceCardID, 2, 3, "")
			},
		}},
	})
}
