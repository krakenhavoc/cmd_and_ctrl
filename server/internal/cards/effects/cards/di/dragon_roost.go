package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dragon Roost — Enchantment {4}{R}{R} (Onslaught):
//
//	"{5}{R}{R}: Create a 5/5 red Dragon creature token with flying."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6dc98143-7c4c-4b75-9bbb-5226d800b1d6",
		Name:         "Dragon Roost",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{5}{R}{R}: Create a 5/5 red Dragon creature token with flying.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
			Cost:    effects.ManaCost("{5}{R}{R}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.CreateToken{Template: effects.TokenCard("5/5 red Dragon with flying"), N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
