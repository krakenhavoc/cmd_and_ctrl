package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sandstone Deadfall — Artifact {3} (Odyssey, S82 gap batch d020, #5613):
//
//	"{T}, Sacrifice two lands and this artifact: Destroy target attacking
//	 creature."
//
// The tap and both sacrifices are the cost (CR 602.2b): two lands the
// controller names plus the artifact itself.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "42c77495-5cdb-4140-827c-b1e017640c3d",
		Name:         "Sandstone Deadfall",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice two lands and this artifact: Destroy target attacking creature.",
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeN(2, "two lands", effects.Land()), effects.SacrificeThis()),
			Targets: effects.TargetCreature("target attacking creature", effects.AttackingCreature()),
			Purpose: game.Purpose{Answers: game.AnswerRemove | game.AnswerSacOutlet, DestroysTarget: true},
			Effect:  effects.DestroyFirstLegalCardTarget,
		}},
	})
}
