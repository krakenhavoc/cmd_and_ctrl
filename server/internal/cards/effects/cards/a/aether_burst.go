package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aether Burst — Instant {1}{U} (Odyssey, S82 gap batch d009, #5613):
//
//	"Return up to X target creatures to their owners' hands, where X is one
//	 plus the number of cards named Aether Burst in all graveyards as you cast
//	 this spell."
//
// The target ceiling is read once as the spell is announced (CR 601.2b, 601.2c)
// by OldD009AetherBurstCount (TargetSpec.MaxFrom), so a copy of Aether Burst
// that hits a graveyard in response changes nothing. Each target still legal on
// resolution is returned (CR 608.2b).
//
// No simplification.
func init() {
	spec := effects.TargetCreature("up to X target creatures").WithCount(0, 0)
	spec.MaxFrom = effects.OldD009AetherBurstCount
	effects.Register(effects.Spec{
		OracleID:     "1e33f39b-a61a-4a09-a541-16cc1bd53d02",
		Name:         "Aether Burst",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{EmptyWhen: game.EmptyWithoutTargets, Answers: game.AnswerRemove, RemovesByBounce: true},
		Targets:      spec,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.BounceEachLegalTarget(ctx.Game, item)
		},
	})
}
