package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reverse Polarity — Instant {W}{W} (Antiquities, S82 OLD b886, #5640):
//
//	"You gain X life, where X is twice the damage dealt to you so far this turn by artifacts."
//
// X is read as the spell resolves, from the turn's record of damage dealt to you: each entry knows
// whether its source was an artifact as it dealt the damage (CR 608.2h), so an artifact that has since
// left, or been turned into something else, still counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c7076e2c-81f1-44ad-a4dd-45a01802d364",
		Name:         "Reverse Polarity",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve:    effects.OldB886ReversePolarity,
	})
}
