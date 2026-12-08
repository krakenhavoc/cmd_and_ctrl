package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Deluge — Instant {2}{U} (Odyssey, S82 gap batch d012, #5613):
//
//	"Tap all creatures without flying."
//
// Every creature without flying on the battlefield, as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cd271e61-0135-484f-ae02-5aaca57c1124",
		Name:         "Deluge",
		Purpose:      game.Purpose{Answers: game.AnswerRestrict},
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.OldD009TapAllCreaturesWithoutFlying(ctx.Game, item)
		},
	})
}
