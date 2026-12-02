package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Roar of the Crowd — Sorcery {3}{R} (Morningtide, #5592):
//
//	"Choose a creature type. Roar of the Crowd deals damage to any target equal to the
//	 number of permanents you control of the chosen type."
//
// Luminescent Rain's creature-type choice made as the spell resolves, the count read
// when the type is chosen (a changeling counts), and the damage dealt to the any
// target chosen as the spell was cast, if it is still legal then (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0ab56978-7add-4427-b10d-4f59ab4b2c5d",
		Name:         "Roar of the Crowd",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if len(ctx.LegalTargets()) == 0 {
				return nil
			}
			effects.ChooseCreatureTypeTail(ctx.Game, ctx.Controller(), ctx.Source(), "Roar of the Crowd — choose a creature type", ctx.ItemTail(roarOfTheCrowdChosen))
			return nil
		},
	})
}

// roarOfTheCrowdChosen is "deals damage to any target equal to the number of
// permanents you control of the chosen type". An on-disk key.
var roarOfTheCrowdChosen = effects.CreatureTypeChosen("then/roar-of-the-crowd-type-chosen", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	targets := ctx.LegalTargets()
	if len(targets) == 0 {
		return nil
	}
	n := effects.PermanentsOfTypeYouControl(ctx.Game, ctx.Controller(), t)
	if n <= 0 {
		return nil
	}
	return effects.DealDamage{Source: ctx.Source(), Target: targets[0].ID, Amount: n}.Apply(ctx)
})
