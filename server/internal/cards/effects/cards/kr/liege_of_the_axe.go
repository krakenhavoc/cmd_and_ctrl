package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Liege of the Axe — Creature — Human Soldier {3}{W}, 2/3 (Legions, S82 OLD gap
// batch d035, #5609):
//
//	"Vigilance
//	 Morph {1}{W} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)
//	 When this creature is turned face up, untap it."
//
// Face down it is a 2/2 with no abilities (CR 708.2a); turned face up it is the
// same object (CR 708.8) and the trigger untaps it, so it can attack or block
// as if it had never tapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "d838969a-b219-4964-bc7e-df0348392bbe",
		Name:             "Liege of the Axe",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"vigilance"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{W}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp("Liege of the Axe — untap it", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.UntapTarget{Target: ctx.Source()}.Apply(ctx)
			}),
		},
	})
}
