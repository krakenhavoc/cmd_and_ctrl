package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Daru Mender — Creature — Human Cleric {W}, 1/1 (Legions, S82 gap batch d031,
// #5609):
//
//	"Morph {W}
//	 When this creature is turned face up, regenerate target creature."
//
// The turned-face-up trigger (CR 708.8) with a target; regenerating creates a
// regeneration shield on it (CR 701.19a), which does nothing if the creature has
// left by resolution (CR 701.19b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "6072c129-9525-4630-b31a-d5d61a944d02",
		Name:             "Daru Mender",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{W}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisIsTurnedFaceUp("Daru Mender — regenerate target creature", effects.RegenerateTheTargetPermanent),
				effects.TargetCreature("target creature")),
		},
	})
}
