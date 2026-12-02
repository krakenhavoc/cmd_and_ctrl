package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Repel — Instant {3}{U} (Odyssey, S82 gap batch d019, #5613):
//
//	"Put target creature on top of its owner's library."
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6e072b3a-7a83-4d77-bae3-72de0e646b81",
		Name:         "Repel",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve:    effects.PutTargetOnTopOfOwnersLibrary,
	})
}
