package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Genetic Recombinator — Artifact — Contraption (Unstable, S82 GAP7 f146,
// #6479):
//
//	"Whenever you crank this Contraption, up to two target creatures each
//	 get +2/+2 until end of turn."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b8ed29be-e95d-4ab0-a85a-9b519716aca3",
		Name:         "Genetic Recombinator",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Genetic Recombinator", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.ClauseTargets(0) {
					if !ctx.IsTargetLegal(t) {
						continue
					}
					if err := (effects.BoostUntilEOT{Target: t.ID, Power: 2, Toughness: 2, Label: "Genetic Recombinator — +2/+2"}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			}), effects.TargetCreature("up to two target creatures").WithCount(0, 2)),
		},
	})
}
