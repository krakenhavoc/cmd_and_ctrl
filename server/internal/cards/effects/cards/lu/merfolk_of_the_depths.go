package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Merfolk of the Depths — Creature — Merfolk Soldier {4}{G/U}{G/U}, 4/2 (Gatecrash, #5565):
//
//	"Flash (You may cast this spell any time you could cast an instant.)"
//
// Flash is the engine keyword (CR 702.8).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "263df914-aea1-48dc-b517-7d515307789e",
		Name:            "Merfolk of the Depths",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
	})
}
