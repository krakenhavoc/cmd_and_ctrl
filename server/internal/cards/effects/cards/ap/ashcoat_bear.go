package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ashcoat Bear — Creature — Bear {1}{G}, 2/2 (Time Spiral, S82 OLD gap batch
// d093, #5596):
//
//	"Flash"
//
// A vanilla body whose one keyword the engine reads off the printed list.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e6d13c0d-23ed-41f5-a726-f18d4bb44c9a",
		Name:            "Ashcoat Bear",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
	})
}
