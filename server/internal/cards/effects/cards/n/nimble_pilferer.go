package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nimble Pilferer — Creature — Human Rogue {1}{B}, 2/1 (Arena Beta, S82 gap7
// f083, #6479):
//
//	"Flash"
//
// Keyword only.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6de183ad-8cdf-4fa6-b17d-5ba1b480849a",
		Name:            "Nimble Pilferer",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
	})
}
