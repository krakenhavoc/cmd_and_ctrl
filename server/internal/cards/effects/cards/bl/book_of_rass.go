package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Book of Rass — Artifact — Book {6} (The Dark, #5638):
//
//	"{2}, Pay 2 life: Draw a card."
//
// Greed's row with a generic {2}: the mana and the life are both
// checked before either is paid, so a player below 2 life cannot
// activate it, and paying the last 2 is legal. No tap, so it can be
// activated any number of times.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a5e3ca74-ec33-4679-9366-8b1a45048783",
		Name:         "Book of Rass",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Pay 2 life: Draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.PayLife(2)),
			Effect:  effects.DrawOneCardEffect,
		}},
	})
}
