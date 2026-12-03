package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Feral Roar — Sorcery {1}{G} (Arena Beta, S82 gap7 f083, #6479):
//
//	"Target creature gets +4/+4 until end of turn."
//
// One pump on one target (Aegis of the Heavens' shape), ending in the
// cleanup step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f3c413ca-835b-4fb2-b600-387c01f314a7",
		Name:         "Feral Roar",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 4, 4)), game.AnswerPump),
		OnResolve:    effects.BoostTheTargetUntilEOT(4, 4, "Feral Roar — +4/+4"),
	})
}
