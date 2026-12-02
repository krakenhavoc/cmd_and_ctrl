package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Baru, Fist of Krosa — Legendary Creature — Human Druid {3}{G}{G}, 4/4
// (Future Sight, S82, #5594):
//
//	"Whenever a Forest enters, green creatures you control get +1/+1 and gain
//	 trample until end of turn.
//	 Grandeur — Discard another card named Baru, Fist of Krosa: Create an X/X
//	 green Wurm creature token, where X is the number of lands you control."
//
// The landfall is any player's Forest (read through the entering permanent's
// subtypes) and the green creatures are the controller's, chosen as the
// trigger resolves (CR 611.2c). Grandeur is an activated ability of the
// permanent whose cost discards another card of the same name (Oriss's
// shape); the Wurm's size is the lands its controller has as the ability
// resolves, set as the token is created.
//
// No simplification.
func init() {
	const name = "Baru, Fist of Krosa"
	effects.Register(effects.Spec{
		OracleID:     "b6021700-992a-4faa-8f83-a9af03dc7296",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.OldD086AForestEntered,
				"Baru — green creatures you control get +1/+1 and gain trample until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					green := effects.And(effects.Creature(), effects.YouControl(), effects.OfColor("G"))
					if err := (effects.BoostUntilEOT{Match: green, Power: 1, Toughness: 1, Label: "Baru — +1/+1"}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantKeywordUntilEOT{Match: green, Keywords: []string{"trample"}, Label: "Baru — trample"}.Apply(ctx)
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Grandeur — Discard another card named Baru, Fist of Krosa: Create an X/X green Wurm creature token, where X is the number of lands you control.",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerValue},
			Cost:    effects.DiscardCardsMatching(1, "another card named "+name, func(c game.Card) bool { return c.Name == name }),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := effects.OldD086LandsYouControl(g, ctx.Controller())
				tok := ctx.TextToken(effects.TokenCard("0/0 green Wurm"))
				tok.Power, tok.Toughness = x, x
				return g.CreateTokenForEffect(ctx.Controller(), tok, 1)
			},
		}},
	})
}
