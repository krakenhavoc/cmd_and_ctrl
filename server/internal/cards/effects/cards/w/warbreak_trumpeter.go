package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Warbreak Trumpeter — Creature — Goblin {R}, 1/1 (Legions, #5609):
//
//	"Morph {X}{X}{R}
//	 When this creature is turned face up, create X 1/1 red Goblin creature
//	 tokens."
//
// Bane of the Living's morph X (CR 702.37f): chosen as the special action is
// taken, paid twice over, and handed to the turned-face-up trigger on the
// event's amount. Turned face up by an effect, nothing chose an X and no
// tokens are made.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "40e5c7fe-4d7a-41c0-8b90-ea0b46a01c9d",
		Name:             "Warbreak Trumpeter",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{X}{X}{R}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp("Warbreak Trumpeter — create X 1/1 red Goblin creature tokens",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					x := ctx.Trigger().Amount()
					if x <= 0 {
						return nil
					}
					return effects.CreateToken{Template: effects.RedGoblinToken(), N: x}.Apply(ctx)
				}),
		},
	})
}
