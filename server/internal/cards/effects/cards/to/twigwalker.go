package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Twigwalker — Creature — Insect {2}{G}, 2/2 (Odyssey, #5613):
//
//	"{1}{G}, Sacrifice this creature: Two target creatures each get +2/+2 until
//	 end of turn."
//
// Ruthless Disposal's two required targets, each boosted as the ability
// resolves if still legal. The Twigwalker is gone as the cost, so it may not be
// one of its own targets in a way that matters: a target that is the Twigwalker is
// illegal by then.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ee90b4c5-f646-47a9-8aa8-393c86e35536",
		Name:         "Twigwalker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{G}, Sacrifice this creature: Two target creatures each get +2/+2 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerSacOutlet},
			Cost:    effects.Plus(effects.ManaCost("{1}{G}"), effects.SacrificeThis()),
			Targets: effects.Beneficial(effects.TargetCreature("two target creatures").WithCount(2, 2)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					if err := (effects.BoostUntilEOT{Target: t.ID, Power: 2, Toughness: 2, Label: "Twigwalker — +2/+2"}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			},
		}},
	})
}
