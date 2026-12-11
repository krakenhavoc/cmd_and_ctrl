package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Machinate — Instant {1}{U}{U} (Darksteel, S82 OLD gap batch d065, #5605):
//
//	"Look at the top X cards of your library, where X is the number of
//	 artifacts you control. Put one of those cards into your hand and the rest
//	 on the bottom of your library in any order."
//
// Impulse's dig with X counted as the spell resolves, through the layered
// view (an artifact creature or an animated artifact counts). With no artifacts
// there is nothing to look at.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "545399a0-f1f5-40bc-bd40-038946df8ad7",
		Name:         "Machinate",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			n := effects.S82OldB260ArtifactsYouControl(ctx.Game, item.Controller)
			if n <= 0 {
				return nil
			}
			return effects.LookAtTopThenTakeOneRestOnBottom(n, "Machinate — put one of them into your hand")(ctx.Game, item)
		},
	})
}
