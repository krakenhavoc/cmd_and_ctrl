package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tsunami — Sorcery {3}{G} (Limited Edition Alpha, S82 OLD batch 905, #5642):
//
//	"Destroy all Islands."
//
// Boil's body at sorcery speed: every land with the Island subtype, basic or
// not, whoever controls it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ef2b1565-7b02-4cab-9031-beb1701ee929",
		Name:         "Tsunami",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyAllMatching{Match: effects.Subtype("Island")}.Apply(ctx)
		},
	})
}
