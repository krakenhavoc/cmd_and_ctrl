package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jandor's Ring — Artifact {6} (Arabian Nights, S82 OLD batch 891, #5641):
//
//	"{2}, {T}, Discard the last card you drew this turn: Draw a card."
//
// The discard is a cost (CR 602.2b) of the last card the activator drew this
// turn, while it is still in their hand (DiscardTheLastCardYouDrewThisTurn,
// #6217): with nothing drawn this turn, or that card gone from the hand, the
// ability can't be activated.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "737db899-dcdb-48f9-8d30-cbbce3ae3434",
		Name:         "Jandor's Ring",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}, Discard the last card you drew this turn: Draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.DiscardTheLastCardYouDrewThisTurn()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return g.DrawNForEffect(item.Controller, 1)
			},
		}},
	})
}
