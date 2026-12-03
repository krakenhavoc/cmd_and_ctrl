package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Potatoes — Artifact — Food {0} (Unknown Event, S82 gap7 f066, #6479):
//
//	"{2}, {T}, Sacrifice Potatoes: Choose one —
//	 • Boil — Potatoes deals 1 damage to any target.
//	 • Mash — Create two Food tokens.
//	 • Stew — Gain 3 life. Draw a card."
//
// A modal activated ability (CR 602.2b): the mode, and Boil's target, are
// chosen as it is activated; the sacrifice is a cost, so Boil's damage is dealt
// by Potatoes as it last existed (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7fc7ceb0-5846-491b-8e6e-8f9f655250f1",
		Name:         "Potatoes",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{2}, {T}, Sacrifice Potatoes: Choose one — Boil: Potatoes deals 1 damage to any target; " +
				"or Mash: create two Food tokens; or Stew: you gain 3 life and draw a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeThis()),
			Modes: effects.ChooseOne(
				effects.ModeDoing("Boil — Potatoes deals 1 damage to any target.", effects.TargetAny(),
					func(item *game.StackItem, ctx *effects.Context, _ int) error {
						return effects.B33DamageChosenTargetFromSource(1)(ctx.Game, item)
					}),
				effects.ModeDoing("Mash — Create two Food tokens.", nil,
					func(item *game.StackItem, ctx *effects.Context, _ int) error {
						return effects.CreateToken{Controller: item.Controller, Template: effects.FoodToken(), N: 2}.Apply(ctx)
					}),
				effects.ModeDoing("Stew — Gain 3 life. Draw a card.", nil,
					func(item *game.StackItem, ctx *effects.Context, _ int) error {
						if err := (effects.GainLife{Player: item.Controller, Amount: 3}).Apply(ctx); err != nil {
							return err
						}
						return effects.DrawCards{Player: item.Controller, N: 1}.Apply(ctx)
					}),
			),
		}},
	})
}
