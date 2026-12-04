package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Contraption Cannon — Artifact {4} (Unstable, S82 GAP7 f145, #6479):
//
//	"{2}, Sacrifice this artifact: It deals damage to any target equal to
//	 the number of Contraptions you control."
//
// The count is taken as the ability resolves (CR 608.2h); the Cannon is no
// Contraption, so it never counts itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "56f998bb-9b06-4622-9b11-5572dd875314",
		Name:         "Contraption Cannon",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Sacrifice this artifact: It deals damage to any target equal to the number of Contraptions you control.",
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.SacrificeThis()),
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Targets: effects.TargetAny(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok {
					return nil
				}
				return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: effects.CountYouControl(ctx, effects.Contraption())}.Apply(ctx)
			},
		}},
	})
}
