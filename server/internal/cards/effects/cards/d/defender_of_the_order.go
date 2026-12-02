package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Defender of the Order — Creature — Human Cleric {3}{W}, 2/4 (Legions, S82 gap
// batch d032, #5609):
//
//	"Morph {W}{W}
//	 When this creature is turned face up, creatures you control get +0/+2 until
//	 end of turn."
//
// The turned-face-up trigger (CR 708.8): every creature its controller controls
// as the trigger resolves, itself included, gets +0/+2 (CR 611.2c: the set is
// fixed as it resolves).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "f9f4c574-ddbe-4ebc-bfda-29cf3e4b7c44",
		Name:             "Defender of the Order",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{W}{W}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp("Defender of the Order — creatures you control get +0/+2 until end of turn", func(g *game.Game, item *game.StackItem) error {
				return effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Power: 0, Toughness: 2, Label: "Defender of the Order — +0/+2"}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
