package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// False Memories — Instant {1}{U} (Torment, S82 gap d003, #5612):
//
//	"Mill seven cards. At the beginning of the next end step, exile seven cards
//	 from your graveyard."
//
// The mill, then a delayed trigger (Whip of Erebos' shape) whose controller names
// the seven cards as it resolves; a graveyard of seven or fewer is exiled whole.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d95dd8cc-ce7d-4d43-afbd-efaa2d3c7a35",
		Name:         "False Memories",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve:    effects.S82OldD003FalseMemories,
	})
}
