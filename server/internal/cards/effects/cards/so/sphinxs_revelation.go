package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sphinx's Revelation — Instant {X}{W}{U}{U} (EDHREC rank 3379):
//
//	"You gain X life and draw X cards."
//
// The Azorius control finisher. X is the announced value the cost
// engine charged; the life is gained before the cards are drawn, in
// printed order, so a lifegain payoff goes on the stack above the
// draws' payoffs.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID: "71d83fca-e40e-4d0e-956d-d0d6da9cc472",
		Name:     "Sphinx's Revelation",
		// #2877: life and cards answer nothing on the stack. #6593: it
		// draws the X the cast announces; the life is not declared (no
		// field holds an X life gain).
		Purpose:      game.Purpose{Answers: game.AnswerValue, DrawsIsX: true},
		XMatters:     true,
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.B32GainLifeThenDraw(item, ctx, ctx.X())
		},
	})
}
