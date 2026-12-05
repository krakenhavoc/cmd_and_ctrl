package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gnomeball Machine — Artifact — Contraption (Unstable, S82 GAP7 f146,
// #6479):
//
//	"Whenever you crank this Contraption, create two 1/1 colorless Gnome
//	 artifact creature tokens."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c97efd47-9f34-4e0b-b6e2-8fd5ccfb0108",
		Name:         "Gnomeball Machine",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCrankThis("Gnomeball Machine", effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Gnome artifact"), N: 2})),
		},
	})
}
