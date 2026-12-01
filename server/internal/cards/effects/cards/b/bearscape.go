package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bearscape — Enchantment {1}{G}{G} (Secret Lair Drop):
//
//	"{1}{G}, Exile two cards from your graveyard: Create a 2/2 green Bear
//	 creature token."
//
// Grim Lavamancer's cost of two cards from the activator's graveyard (named at
// announce, any two, CR 602.2b), and one Bear token (the table's 2/2 green Bear)
// as the ability resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7e481e22-4122-4259-8978-4727eb307195",
		Name:         "Bearscape",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Label:   "{1}{G}, Exile two cards from your graveyard: Create a 2/2 green Bear creature token.",
			Cost:    effects.Plus(effects.ManaCost("{1}{G}"), effects.ExileFromGraveyard(2, "two cards", nil)),
			Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 green Bear"), N: 1}),
		}},
	})
}
