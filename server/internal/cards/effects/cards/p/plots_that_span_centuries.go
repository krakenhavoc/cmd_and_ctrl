package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Plots That Span Centuries — Scheme (Duskmourn Commander, GAP7 batch
// f216, seams S7-19 and S7-23, #6479):
//
//	"When you set this scheme in motion, the next time you would set a
//	 scheme in motion, set three schemes in motion instead."
//
// The trigger records a one-shot replacement (CR 614.5) on the archenemy
// (game.SetSchemesInMotionInsteadNextForEffect): the next set in motion,
// the turn-based action of CR 904.9 or any effect's, sets three schemes in
// motion one at a time instead (CR 701.32c), each one's "when you set this
// scheme in motion" triggering. It does not replace the set in motion
// that put it face up: that has already happened.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "18614bab-42af-47f8-a7eb-b961e96e661a",
		Name:         "Plots That Span Centuries",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Plots That Span Centuries — the next time you would set a scheme in motion, set three schemes in motion instead",
				func(g *game.Game, item *game.StackItem) error {
					g.SetSchemesInMotionInsteadNextForEffect(item.Controller, 3)
					return nil
				}),
		},
	})
}
