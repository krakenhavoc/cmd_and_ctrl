package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dogsnail Engine — Artifact — Contraption (Unstable, S82 GAP7 f146,
// #6479):
//
//	"Whenever you crank this Contraption, target player gains life equal to
//	 the greatest power among creatures you control."
//
// The power is read as the trigger resolves (CR 608.2h), through the
// layers; with no creature it is 0.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "30919630-a809-48d0-b5b1-edc02d3c36cd",
		Name:         "Dogsnail Engine",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Dogsnail Engine", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok || t.Kind != game.TargetPlayer {
					return nil
				}
				return effects.GainLife{Player: t.ID, Amount: effects.GreatestPowerYouControlNow(ctx)}.Apply(ctx)
			}), effects.TargetPlayer("target player")),
		},
	})
}
