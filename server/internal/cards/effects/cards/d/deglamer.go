package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Deglamer — Instant {1}{G} (Morningtide, #5592):
//
//	"Choose target artifact or enchantment. Its owner shuffles it into their
//	 library."
//
// Riftsweeper's tuck-and-shuffle body (the owner's library, and the owner
// shuffles whether or not the card arrived, CR 701.24c) on a spell with an
// artifact-or-enchantment target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "049d2e18-8fa9-44d9-8618-f675592cb624",
		Name:         "Deglamer",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target artifact or enchantment", effects.Or(effects.Artifact(), effects.Enchantment())),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.TrekB9ShuffleTargetsIntoOwnersLibraries(ctx.Game, ctx.Item)
		},
	})
}
