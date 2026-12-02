package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chaotic Aether — Phenomenon (Planechase, GAP7 seam S7-01, #6479):
//
//	"When you encounter Chaotic Aether, each blank roll of the planar die
//	 is a {CHAOS} roll until a player planeswalks away from a plane. (Then
//	 planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5). The encounter ability sets the
// table's rule (game.PlanechaseState.BlankIsChaos): a planar roll that
// lands on a blank face shows chaos, so every face-up plane's chaos
// ability triggers (CR 311.7). It lasts until any player planeswalks away
// from a plane card; planeswalking away from Chaotic Aether itself, which
// the planar controller does once the ability has resolved (CR 704.6f),
// is not planeswalking away from a plane.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6dc67a65-31bf-4535-9e02-8f6d6ecefde5",
		Name:         "Chaotic Aether",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Chaotic Aether — each blank roll of the planar die is a chaos roll until a player planeswalks away from a plane",
				func(g *game.Game, _ *game.StackItem) error {
					g.SetBlankPlanarRollsAreChaosForEffect()
					return nil
				}),
		},
	})
}
