package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Last Word — Instant {2}{U}{U} (Darksteel, S82 OLD gap batch d065, #5605):
//
//	"This spell can't be countered.
//	 Counter target spell."
//
// Cancel's body with the printed uncounterable line: Spec.CantBeCountered
// makes the spell itself immune, so a Cancel aimed at it does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "33d6a17a-0112-4d4f-a24a-0769360408a8",
		Name:            "Last Word",
		Purpose:         game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Completeness:    effects.CompletenessFull,
		CantBeCountered: true,
		Targets:         effects.TargetSpell("target spell"),
		OnResolve:       effects.CounterTheTargetSpell,
	})
}
