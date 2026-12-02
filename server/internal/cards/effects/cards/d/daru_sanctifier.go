package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Daru Sanctifier — Creature — Human Cleric {3}{W}, 1/4 (Legions, S82 gap batch
// d031, #5609):
//
//	"Morph {1}{W}
//	 When this creature is turned face up, destroy target enchantment."
//
// The turned-face-up trigger (CR 708.8) with a target enchantment, destroyed as
// it resolves (CR 701.8a) unless it is indestructible or has left.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "7e81539e-b790-41eb-bd5e-d1de130b46a1",
		Name:             "Daru Sanctifier",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{W}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisIsTurnedFaceUp("Daru Sanctifier — destroy target enchantment", effects.DestroyFirstLegalTarget),
				effects.TargetPermanent("target enchantment", effects.Enchantment())),
		},
	})
}
