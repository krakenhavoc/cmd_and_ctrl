package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Clock of Omens — Artifact {4} (Magic 2013, S82 OLD gap batch c017, #5568):
//
//	"Tap two untapped artifacts you control: Untap target artifact."
//
// Benthicore's tap-two cost over artifacts: it has no {T} symbol, so an
// artifact that arrived this turn can pay it (CR 302.6), and the Clock is an
// artifact itself, so it may tap itself as one of the two. The target is
// chosen as the ability is put on the stack (Voltaic Key's).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5d0f4665-aa10-4251-b590-129b59274fb3",
		Name:         "Clock of Omens",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "Tap two untapped artifacts you control: Untap target artifact.",
			Cost: game.AbilityCost{TapOthers: &game.TapOthersCost{
				Count:  2,
				Filter: effects.TargetPermanent("two untapped artifacts you control", effects.Artifact()),
				Label:  "two untapped artifacts you control",
			}},
			Targets: effects.Beneficial(effects.TargetPermanent("target artifact", effects.Artifact())),
			Effect:  effects.UntapFirstLegalTarget,
		}},
	})
}
