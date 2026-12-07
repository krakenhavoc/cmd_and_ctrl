package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Educated Detective — Creature — Weird Detective {3}{U}, 2/4 (Unknown Event playtest):
//
//	"{1}{U}, {T}: Surveil 1. If all your commanders have been revealed, draw a card instead."
//
// "If all your commanders have been revealed" is the engine's CommandersAllRevealedForEffect: every commander
// begins the game face up (CR 903.6), so it is yes for every seated player (S7-22, docs/adding-cards.md).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b91d4d0d-52f7-47f3-bfc9-b38263b9cf11",
		Name:         "Educated Detective",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{U}, {T}: Surveil 1. If all your commanders have been revealed, draw a card instead.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
			Cost:    effects.Plus(effects.ManaCost("{1}{U}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if g.CommandersAllRevealedForEffect(item.Controller) {
					return effects.DrawCards{N: 1}.Apply(ctx)
				}
				return effects.Surveil{Player: item.Controller, N: 1}.Apply(ctx)
			},
		}},
	})
}
