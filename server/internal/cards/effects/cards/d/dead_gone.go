package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dead // Gone — Instant // Instant, split {R} // {2}{R} (Planar Chaos, #5595,
// S82 gap batch d081):
//
//	Dead: "Dead deals 2 damage to target creature."
//	Gone: "Return target creature you don't control to its owner's hand."
//
// A split card registers its halves as faces: Dead under the bare oracle ID,
// Gone under "<oracle>#1". Dead is Shock aimed at creatures; Gone is Unsummon
// with "you don't control" on the target clause.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86790a10-c564-44b7-a177-1e66ab9afe77",
		Name:         "Dead",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.ForTargets(effects.DamageToTarget(0, 2)),
		OnResolve:    effects.DamageToFirstTargetStep(2),
	})
	effects.Register(effects.Spec{
		OracleID:     "86790a10-c564-44b7-a177-1e66ab9afe77#1",
		Name:         "Gone",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, RemovesByBounce: true},
		Targets:      effects.TargetCreature("target creature you don't control", effects.YouDontControl()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.BounceChosenTarget(ctx.Game, item)
		},
	})
}
