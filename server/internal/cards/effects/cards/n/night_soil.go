package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Night Soil — Enchantment {G}{G} (Fallen Empires; Commander 2013, S82,
// #5560):
//
//	"{1}, Exile two creature cards from a single graveyard: Create a 1/1
//	 green Saproling creature token."
//
// The exile is game.ExileCost.SingleGraveyard (ExileFromASingleGraveyard):
// the activator names two creature cards from any one player's graveyard,
// never one from each of two (CR 601.2h, 602.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3165fe8f-52d7-40f7-bb14-8f4300a564e6",
		Name:         "Night Soil",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, Exile two creature cards from a single graveyard: Create a 1/1 green Saproling creature token.",
			Purpose: game.Purpose{Tokens: 1, Answers: game.AnswerMakesBlocker},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.ExileFromASingleGraveyard(2, "two creature cards", func(c game.Card) bool { return c.HasCardType("creature") })),
			Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Saproling"), N: 1}),
		}},
	})
}
