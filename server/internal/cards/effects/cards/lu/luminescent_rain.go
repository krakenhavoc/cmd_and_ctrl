package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Luminescent Rain — Instant {2}{G} (Morningtide, #5592):
//
//	"Choose a creature type. You gain 2 life for each permanent you control of
//	 that type."
//
// Karona's creature-type choice (CreatureTypeChosen) with the count read as the
// spell resolves: the permanents the caster controls with the chosen type, a
// changeling's included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7e23a2e7-b8b3-424f-8922-a1adb1db3f4d",
		Name:         "Luminescent Rain",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			effects.ChooseCreatureTypeTail(ctx.Game, ctx.Controller(), ctx.Source(), "Luminescent Rain — choose a creature type", ctx.ItemTail(luminescentRainChosen))
			return nil
		},
	})
}

// luminescentRainChosen is "You gain 2 life for each permanent you control of
// that type". An on-disk key.
var luminescentRainChosen = effects.CreatureTypeChosen("then/luminescent-rain-type-chosen", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	n := effects.PermanentsOfTypeYouControl(ctx.Game, ctx.Controller(), t)
	if n == 0 {
		return nil
	}
	return effects.GainLife{Player: ctx.Controller(), Amount: 2 * n}.Apply(ctx)
})
