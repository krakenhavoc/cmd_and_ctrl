package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Interdisciplinary Studies — Instant {2}{U} (Alchemy: Strixhaven, S82 GAP7
// batch f111, #6479):
//
//	"Seek a multicolored card.
//	 Learn."
//
// A multicolored card has two or more colors. The seek (seek.go, seam S7-03)
// takes one at random; then the controller learns (CR 701.48a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1d84cdfc-7d7a-44e6-868e-2c3e73d2dc8f",
		Name:         "Interdisciplinary Studies",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1, Learn: 1, Answers: game.AnswerValue},
		OnResolve: effects.ResolveSteps(
			effects.Seek{N: 1, Match: func(c game.Card) bool { return len(c.EffectiveColors()) >= 2 }},
			effects.Learn{},
		),
	})
}
