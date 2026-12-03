package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Time Distortion — Phenomenon (Planechase Anthology, GAP7 seam S7-01,
// #6479):
//
//	"When you encounter Time Distortion, reverse the game's turn order.
//	 (For example, if play had proceeded clockwise around the table, it
//	 now goes counterclockwise. Then planeswalk away from this
//	 phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5): Aeon Engine's reversal
// (Game.TurnOrderReversed, #6223), so the next turn, every priority pass
// and every APNAP walk go the other way round the table. A second
// encounter turns it back. The planar controller planeswalks away once it
// has resolved (CR 704.6f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e19e8895-f8a4-4995-8dd4-2821c6469126",
		Name:         "Time Distortion",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Time Distortion — reverse the game's turn order", func(g *game.Game, _ *game.StackItem) error {
				g.ReverseTurnOrderForEffect()
				return nil
			}),
		},
	})
}
