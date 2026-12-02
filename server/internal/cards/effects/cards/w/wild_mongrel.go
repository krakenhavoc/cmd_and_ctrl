package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wild Mongrel — Creature — Dog {1}{G}, 2/2 (Odyssey, #5613):
//
//	"Discard a card: This creature gets +1/+1 and becomes the color of your choice
//	 until end of turn."
//
// Oona's Prowler's discard cost (a card the controller picks as it is announced),
// then +1/+1 until end of turn and Spiritmonger's colour choice, asked as the
// ability resolves, setting the colour to that one alone until end of turn (CR 105.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e9441ab3-7a17-4f9b-a873-e5e82f6e9690",
		Name:         "Wild Mongrel",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Discard a card: This creature gets +1/+1 and becomes the color of your choice until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: 1}},
			Cost:    effects.DiscardACard(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				if err := effects.ThisGetsUntilEndOfTurn(1, 1, "Wild Mongrel — +1/+1")(g, item); err != nil {
					return err
				}
				effects.ChooseColorTail(game.ColorForBenefit, g, item.Controller, item.SourceCardID,
					"Wild Mongrel — choose a color", effects.NewContext(g, item).ItemTail(wildMongrelColorChosen))
				return nil
			},
		}},
	})
}

// wildMongrelColorChosen makes the Mongrel the chosen colour until end of turn, if it
// is still the permanent that asked. An on-disk key.
var wildMongrelColorChosen = effects.CardTail("wild-mongrel/color-chosen", func(ctx *effects.Context, o game.TailOutcome) error {
	color := o.Tail.Word
	if color == "" || !effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
		return nil
	}
	return effects.ScopedEffectFor{
		Target:   ctx.Item.SourceCardID,
		Mods:     []game.Mod{game.SetColorsMod(color)},
		Duration: effects.DurationUntilEndOfTurn(ctx),
		Label:    "Wild Mongrel — " + game.ColorName(color),
	}.Apply(ctx)
})
