package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Great Defender — Instant {W} (Legends, S82 OLD batch 872):
//
//	"Target creature gets +0/+X until end of turn, where X is its mana value."
//
// Subdue's toughness boost: X is the target's mana value as the spell resolves
// (a token or a land has none, so it gets nothing).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c84496bc-6421-4930-a118-b0f9ee7e13f6",
		Name:         "Great Defender",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0)), game.AnswerPump),
		OnResolve:    effects.OldB872GreatDefender,
	})
}
