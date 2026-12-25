package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sanctum of Serra — Plane — Serra's Realm (Planechase Anthology):
//
//	"When you planeswalk away from Sanctum of Serra, destroy all nonland
//	 permanents.
//	 Whenever chaos ensues, you may have your life total become 20."
//
// "Become 20" is a life change by the difference (CR 119.5), gain or loss,
// so a player already above 20 loses life; it is optional ("you may").
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f0c8ce35-b627-485c-bd64-d7eae47b8efa",
		Name:         "Sanctum of Serra",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepNonlandPermanents, How: game.SweepDestroy}},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithSweep(effects.WhenYouPlaneswalkAwayFromThis("Sanctum of Serra — destroy all nonland permanents",
				effects.Do(effects.DestroyAllMatching{Match: effects.Nonland()})), game.Sweep{Matches: game.SweepNonlandPermanents, How: game.SweepDestroy}),
			effects.WheneverChaosEnsues("Sanctum of Serra — you may have your life total become 20",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "Sanctum of Serra — have your life total become 20?",
						Then:     sanctumOfSerraLifeBecomes,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// sanctumOfSerraLifeBecomes is the "yes": the asker's life total becomes 20.
// An on-disk key: never renamed, never reused.
var sanctumOfSerraLifeBecomes = effects.MayYes("confirm/sanctum-of-serra-life-becomes-20", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	return effects.B31LifeBecomes(ctx, r.Chooser, 20)
})
