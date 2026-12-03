package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Panopticon — Plane — Mirrodin (March of the Machine Commander, S82 gap7
// f003, #6479):
//
//	"When you planeswalk to Panopticon, draw a card.
//	 At the beginning of your draw step, draw an additional card.
//	 Whenever chaos ensues, draw a card."
//
// A plane (ADR 0216 §6), "you" being the planar controller (CR 901.6), who
// is the active player, so "your draw step" is the draw step of the turn
// the plane is face up in. The starting plane is not planeswalked to (CR
// 901.5) and does not draw. The draw-step card is a triggered ability
// (Heightened Awareness's shape), drawn after the turn's draw (CR 504.1).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cd8ce6f1-9753-40a7-a625-5ed63c15c29e",
		Name:         "Panopticon",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("Panopticon — when you planeswalk to Panopticon, draw a card", effects.Do(effects.DrawCards{N: 1})),
			effects.On(game.EventBeginDrawStep, effects.ByYou, "Panopticon — draw an additional card", effects.Do(effects.DrawCards{N: 1})),
			effects.WheneverChaosEnsues("Panopticon — whenever chaos ensues, draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
