package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Recycla-bird — Creature — Bird {U}, 1/1 (Mystery Booster 2 playtest, #6479):
//
//	"Flying
//	 When Recycla-bird dies, put a flying counter on target creature you control."
//
// A dies trigger with a target chosen as it goes on the stack (CR 603.3d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3a8c92a9-22fe-4d03-b3fd-d9a699ad60a8",
		Name:            "Recycla-bird",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisDies("Recycla-bird — put a flying counter on target creature you control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := ctx.ClauseTarget(0)
					if !ok {
						return nil
					}
					return effects.AddCounter{Target: t.ID, Kind: game.CounterFlying, N: 1}.Apply(ctx)
				}),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}
