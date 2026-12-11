package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aven Reedstalker — Creature — Bird Warrior {3}{U}, 2/3 (Foundations
// Jumpstart, #5929):
//
//	"Flash
//	 Flying"
//
// Two printed keywords and nothing else.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d9f43942-4296-417d-a180-5b4f64e4b12d",
		Name:            "Aven Reedstalker",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
	})
}
