package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Planewide Disaster — Phenomenon (Planechase, GAP7 seam S7-01, #6479):
//
//	"When you encounter Planewide Disaster, destroy all creatures. (Then
//	 planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5): Day of Judgment's sweep
// (effects.WrathDestroyAllCreatures, simultaneous, regeneration allowed).
// The planar controller planeswalks away once it has resolved (CR 704.6f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a34b272b-084b-4ff1-8b02-d95116ccfeab",
		Name:         "Planewide Disaster",
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy}},
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithSweep(effects.WhenYouEncounterThis("Planewide Disaster — destroy all creatures", func(g *game.Game, item *game.StackItem) error {
				return effects.WrathDestroyAllCreatures(item, effects.NewContext(g, item))
			}), game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy}),
		},
	})
}
