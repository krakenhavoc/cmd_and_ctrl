package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Cannon — Artifact {4} (Fifth Dawn, #5604):
//
//	"{2}: This artifact deals 1 damage to any target. Sacrifice this
//	 artifact."
//
// One ability: the damage, then the sacrifice. With an illegal target at
// resolution the whole ability does nothing (CR 608.2b), the sacrifice
// included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c939e74d-4206-4ad1-bdaa-84103db0ac41",
		Name:         "Goblin Cannon",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: This artifact deals 1 damage to any target. Sacrifice this artifact.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.DamageToTarget(0, 1))},
			Cost:    effects.ManaCost("{2}"),
			Targets: effects.TargetAny(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if err := effects.DamageToFirstTargetStep(1)(item, effects.NewContext(g, item)); err != nil {
					return err
				}
				return effects.SacrificeThisIfStillOnBattlefield(g, item)
			},
		}},
	})
}
