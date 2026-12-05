package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dispatch Dispensary — Artifact — Contraption (Unstable, S82 GAP7 f145,
// #6479):
//
//	"Whenever you crank this Contraption, create a 2/2 black Rogue creature
//	 token with menace."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "18d8eff2-4f0f-42c2-beb5-95b3c3df2603",
		Name:         "Dispatch Dispensary",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCrankThis("Dispatch Dispensary", effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 black Rogue with menace"), N: 1})),
		},
	})
}
