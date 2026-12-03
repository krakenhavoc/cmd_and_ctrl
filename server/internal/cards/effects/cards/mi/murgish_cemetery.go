package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Murgish Cemetery — Enchantment {4}{B}{B} (Astral, digital):
//
//	"{3}{B}, Discard a card: Create an X/X black Zombie creature token, where X
//	 is a number from 2 to 6 chosen at random."
//
// X is drawn from the keyed pick stream as the ability resolves, each whole
// number from 2 to 6 equally likely, and the token is made at that size; it
// never has another. The discard is a cost, paid before the draw.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "13a4d0a2-211b-41a9-809f-30025326ac51",
		Name:         "Murgish Cemetery",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{B}, Discard a card: Create an X/X black Zombie creature token, where X is a number from 2 to 6 chosen at random.",
			Purpose: game.Purpose{Tokens: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{3}{B}"), effects.DiscardACard()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := effects.OldF092RandomBetween(g, item.Controller, item.SourceCardID, 2, 6)
				return effects.CreateToken{Template: game.Card{
					Name:      "Zombie",
					TypeLine:  "Token Creature — Zombie",
					Power:     x,
					Toughness: x,
					Colors:    []string{"B"},
				}, N: 1}.Apply(ctx)
			},
		}},
	})
}
