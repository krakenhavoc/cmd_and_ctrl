package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tax Draw — Instant {3}{U} (Unknown Event, #6479):
//
//	"Draw cards equal to your highest commander tax among your commanders.
//	 (For example, if you've cast your one commander from your command zone
//	 twice, draw four cards.)"
//
// Read as the spell resolves; no tax draws nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6262e8e-708c-4eab-84a2-154f65bde6fc",
		Name:         "Tax Draw",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DrawCards{Player: ctx.Controller(), N: effects.HighestCommanderTax(ctx.Game, ctx.Controller())}.Apply(ctx)
		},
	})
}
