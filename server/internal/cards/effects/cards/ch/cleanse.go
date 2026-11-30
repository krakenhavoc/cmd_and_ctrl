package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cleanse — Sorcery {2}{W}{W} (Legends, S82 OLD batch 876, #5639):
//
//	"Destroy all black creatures."
//
// Every black creature on the battlefield, whoever controls it, judged through the layers
// as the spell resolves; regeneration and indestructible apply.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a610c77c-fe31-4465-a1c1-392db4ce4ed1",
		Name:         "Cleanse",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyAllMatching{Match: effects.And(effects.Creature(), effects.OfColor("B"))}.Apply(ctx)
		},
	})
}
