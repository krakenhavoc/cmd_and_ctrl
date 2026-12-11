package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jace's Ingenuity — Instant {3}{U}{U} (Magic 2011, #5579):
//
//	"Draw three cards."
//
// Divination's draw at three.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ce588fd3-642e-4df9-8061-6fcfc6e81270",
		Name:         "Jace's Ingenuity",
		Purpose:      game.Purpose{Draws: 3, Answers: game.AnswerValue},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DrawCards{Player: ctx.Controller(), N: 3}.Apply(ctx)
		},
	})
}
