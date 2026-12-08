package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Value Knight — Legendary Creature — Human Knight {3}{U}, 1/1
// (Unknown Event playtest; S82 seam S10-18, batch j019):
//
//	"When The Value Knight enters the battlefield, create Syr Acha, a 1/1
//	 legendary red artifact creature Food Knight token with "{2}, {T},
//	 Sacrifice this token: You gain 3 life. Until end of turn, if you would
//	 draw a card, draw two cards instead."
//	 Whenever you draw a card, put a +1/+1 counter on The Value Knight."
//
// Syr Acha is a token the card's own text describes in full (S9-01, Q18
// (a)), so it is a self-defined token row with its one ability. Its "until
// end of turn, if you would draw a card, draw two cards instead" is a
// replacement the ability leaves behind after the token has been sacrificed,
// so it is game.ModDrawsDoubled, a ScopedEffect record naming the ability's
// controller and lasting until end of turn (CR 611.2a). Every card drawn,
// the doubled ones included, is a draw The Value Knight's trigger sees.
//
// No simplification.
func init() {
	const oracle = "30e1cddd-686a-437d-96ac-1bcb8f22f74c"
	syrAcha := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug: "syr-acha",
		Card: game.Card{Name: "Syr Acha", TypeLine: "Legendary Token Artifact Creature — Food Knight",
			Power: 1, Toughness: 1, Colors: []string{"R"}},
		Text: "{2}, {T}, Sacrifice this token: You gain 3 life. Until end of turn, if you would draw a card, draw two cards instead.",
		Activated: []game.ActivatedAbilityShape{{
			Label: "{2}, {T}, Sacrifice this token: You gain 3 life. Until end of turn, if you would draw a card, draw two cards instead",
			Cost: game.AbilityCost{
				Tap:           true,
				SacrificeSelf: true,
				Mana:          "{2}",
			},
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if err := (effects.GainLife{Player: item.Controller, Amount: 3}).Apply(effects.NewContext(g, item)); err != nil {
					return err
				}
				g.DrawsDoubledUntilEndOfTurnForEffect(item.SourceCardID, item.Controller, item.Controller,
					"Syr Acha: if you would draw a card, draw two cards instead")
				return nil
			},
		}},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "The Value Knight",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Value Knight — create Syr Acha, a 1/1 legendary red artifact creature Food Knight token",
				func(g *game.Game, item *game.StackItem) error {
					return g.CreateTokenForEffect(item.Controller, effects.NewContext(g, item).TextToken(syrAcha), 1)
				}),
			effects.WheneverYouDraw("The Value Knight — put a +1/+1 counter on The Value Knight",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
