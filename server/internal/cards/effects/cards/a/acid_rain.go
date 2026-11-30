package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Acid Rain — Sorcery {3}{U} (Legends, S82 OLD batch 876, #5639):
//
//	"Destroy all Forests."
//
// Boil's sweep over the Forest subtype: every land with it, basic or not, whoever
// controls it.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6ae3c3a2-bd17-4fea-ae27-9d2d1eaf8cc0",
		Name:         "Acid Rain",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyAllMatching{Match: effects.Subtype("Forest")}.Apply(ctx)
		},
	})
}
