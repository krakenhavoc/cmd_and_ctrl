package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Clock of DOOOOOOOOOOOOM! — Artifact {4} (Unstable, S82 GAP7 f145, #6479):
//
//	"{4}, {T}: Move the CRANK! counter to your Contraption deck's next
//	 sprocket and crank any number of that sprocket's Contraptions."
//
// The same move and the same optional crank as the turn-based action of
// the precombat main phase (game.CrankNextSprocketForEffect): the crank
// counter wraps from sprocket 3 to 1, and each Contraption cranked is
// announced, so its "whenever you crank this Contraption" triggers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "42617d1f-e00a-47e7-ae34-39654ea00ec5",
		Name:         "Clock of DOOOOOOOOOOOOM!",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}, {T}: Move the CRANK! counter to your Contraption deck's next sprocket and crank any number of that sprocket's Contraptions.",
			Cost:    effects.Plus(effects.ManaCost("{4}"), game.AbilityCost{Tap: true}),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return g.CrankNextSprocketForEffect(ctx.Controller(), ctx.Source())
			},
		}},
	})
}
