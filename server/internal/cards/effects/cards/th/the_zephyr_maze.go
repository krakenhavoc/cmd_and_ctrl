package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Zephyr Maze — Plane — Kyneth (Planechase Anthology):
//
//	"Creatures with flying get +2/+0.
//	 Creatures without flying get -2/-0.
//	 Whenever chaos ensues, target creature gains flying until end of turn."
//
// Gravitational Shift's two layer-7 statics (read through the layered
// keyword view), and a targeted chaos ability.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2d84be6d-49a5-4200-8cd3-d8653dfd0899",
		Name:         "The Zephyr Maze",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.Labelled(effects.B16Anthem(effects.CrosswindsCreaturesWithFlying, 2, 0), "Creatures with flying get +2/+0."),
			effects.Labelled(effects.B16Anthem(func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature() && !game.HasKeyword(target, "flying")
			}, -2, 0), "Creatures without flying get -2/-0."),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("The Zephyr Maze — target creature gains flying until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.GrantKeywordUntilEOT{Target: t, Keywords: []string{"flying"}, Label: "The Zephyr Maze — flying until end of turn"}.Apply(ctx)
				}),
				effects.TargetCreature("target creature")),
		},
	})
}
