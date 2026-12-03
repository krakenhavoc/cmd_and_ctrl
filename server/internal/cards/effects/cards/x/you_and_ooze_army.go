package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// You and Ooze Army? — Sorcery {3}{G} (Unknown Event, S82 gap7 f081, #6479):
//
//	"Amass Oozes X, where X is the number of creature types among
//	 creatures on the battlefield. Don't count changelings. That would be
//	 ridiculous."
//
// X is counted as the spell resolves, over every creature on the
// battlefield (yours and everyone's) through the layered view. A creature
// with changeling (CR 702.73a) is skipped whole, the way the engine's own
// "creature types among creatures on the battlefield" reads
// (CastCreatureTypeCandidatesForEffect), so it never contributes its
// every-type. The amass is CR 701.47a: it makes a 0/0 black Ooze Army if
// you control none, and X may be 0, which still makes the Army.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cc51796f-e29c-4aa2-a12c-faf8493ccc42",
		Name:         "You and Ooze Army?",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.Amass{Subtype: "Ooze", N: len(ctx.Game.CastCreatureTypeCandidatesForEffect())}.Apply(ctx)
		},
	})
}
