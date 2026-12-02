package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fixed Point in Time — Phenomenon (Doctor Who, GAP7 seam S7-01, #6479):
//
//	"When you encounter Fixed Point in Time, until your next turn, if a
//	 player would planeswalk as a result of rolling the planar die, chaos
//	 ensues instead. (Then planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5). The encounter ability leaves a
// stored rule (game.ModPlanarDieWalkIsChaos) that outlives the phenomenon:
// until the planar controller's next turn, the planeswalking ability a
// planar die roll triggers (CR 901.8) makes chaos ensue instead (CR
// 311.7), so every face-up plane's chaos ability triggers. A planeswalk
// any other effect asks for, and the planeswalk away from this phenomenon
// (CR 704.6f), are not replaced.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "be9870be-cf1b-44ea-a129-8f3711901b16",
		Name:         "Fixed Point in Time",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Fixed Point in Time — until your next turn, a planeswalk from the planar die is chaos instead",
				func(g *game.Game, item *game.StackItem) error {
					g.PlanarDieWalksAreChaosUntilYourNextTurnForEffect(item.SourceCardID, item.Controller, "Fixed Point in Time")
					return nil
				}),
		},
	})
}
