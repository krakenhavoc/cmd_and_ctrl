package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vex — Instant {2}{U} (Darksteel, S82 OLD gap batch d068, #5605):
//
//	"Counter target spell. That spell's controller may draw a card."
//
// Cancel's counter with Soldevi Heretic's "may draw" asked of the OTHER player: the
// spell's controller is read before the spell leaves the stack (OldD068Vex) and is
// asked whether to draw even when the counter did nothing (an uncounterable spell).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fd6ba826-e7b1-4375-8aaf-c3cd3dc7ba07",
		Name:         "Vex",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetSpell("target spell"),
		OnResolve:    effects.OldD068Vex,
	})
}
