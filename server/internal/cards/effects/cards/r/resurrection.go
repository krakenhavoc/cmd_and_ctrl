package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Resurrection — Sorcery {2}{W}{W} (Limited Edition Alpha, S82 OLD batch 906, #5642):
//
//	"Return target creature card from your graveyard to the battlefield."
//
// Zombify in white: the target is a creature card in the caster's own
// graveyard, and it returns under the caster's control (it is also their
// card).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "837417d8-8260-486d-a3ed-3b5711eaf34a",
		Name:         "Resurrection",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreatureInYourGraveyard(),
		Purpose:      effects.ForTargets(effects.Reanimates(0)),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			_, _ = effects.ReanimateSingleTarget(ctx, ctx.Controller())
			return nil
		},
	})
}
