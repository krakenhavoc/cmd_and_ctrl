package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rampant Growth — Sorcery {1}{G}:
//
//	"Search your library for a basic land card, put it onto the
//	battlefield tapped, then shuffle."
//
// Cultivate's smaller cousin: one search, tapped, shuffle. The
// controller picks which basic (S22) — a library holding exactly one
// basic skips the prompt, because a modal with one button is worse
// than no modal.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8539f295-5d58-4436-a73a-b9277c4c7795",
		Name:         "Rampant Growth",
		Purpose:      game.Purpose{SearchesLibrary: true, Lands: 1, Answers: game.AnswerValue},
		Completeness: effects.CompletenessFull,
		OnResolve:    effects.RampantGrowthSearch(),
	})
}
