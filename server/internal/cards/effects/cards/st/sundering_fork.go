package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sundering Fork — Artifact — Contraption (Unstable, S82 GAP7 f149, #6479):
//
//	"Whenever you crank this Contraption, destroy target artifact."
//
// Any artifact, yours or not, this Contraption included. The target is
// chosen as the trigger goes on the stack and re-checked as it resolves
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fe8a5a54-ff20-4061-8c58-a42ac1acade7",
		Name:         "Sundering Fork",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Sundering Fork", func(g *game.Game, item *game.StackItem) error {
				return effects.DestroyTheTargetPermanent(item, effects.NewContext(g, item))
			}), effects.TargetPermanent("target artifact", effects.Artifact())),
		},
	})
}
