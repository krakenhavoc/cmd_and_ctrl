package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tactical Advantage — Instant {W} (Arena Beta, S82 gap7 f084, #6479):
//
//	"Target blocking or blocked creature you control gets +2/+2 until end of
//	 turn."
//
// The pick is a creature you control that is blocking (CR 506.4) or blocked
// (CR 509.1h, still blocked once its blockers are gone); outside combat
// nothing qualifies. The pump is one +2/+2 until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1e3f31cc-a295-4688-abd1-c7d543fe6f7a",
		Name:         "Tactical Advantage",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target blocking or blocked creature you control", effects.YouControl(), effects.Or(effects.BlockingCreature(), effects.BlockedCreature())),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2)), game.AnswerPump),
		OnResolve:    effects.BoostTheTargetUntilEOT(2, 2, "Tactical Advantage — +2/+2"),
	})
}
