package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Natural Selection — Instant {G} (Limited Edition Alpha, S82 OLD b898, #5642):
//
//	"Look at the top three cards of target player's library, then put them
//	 back in any order. You may have that player shuffle."
//
// Elemental Augury's look-and-reorder at a target player's library, then the
// caster's "may" (Ponder's shuffle question) shuffles that player's library.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "57f90b30-bcb0-447e-8788-5c5ded187207",
		Name:         "Natural Selection",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.NaturalSelectionResolve(ctx.Game, item)
		},
	})
}
