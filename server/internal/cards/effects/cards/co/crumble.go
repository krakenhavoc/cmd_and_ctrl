package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crumble — Instant {G} (Antiquities, S82 OLD b888, #5640):
//
//	"Destroy target artifact. It can't be regenerated. That artifact's controller gains life equal to
//	 its mana value."
//
// The mana value and the controller are read before the destruction (CR 608.2h; an {X} in the cost is 0 on the
// battlefield), and the life is gained whether or not the destroy worked, as long as the target was still legal.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8d6e39b0-a190-40a0-a8e1-ee82f477376f",
		Name:         "Crumble",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target artifact", effects.Artifact()),
		OnResolve:    effects.OldB888Crumble,
	})
}
