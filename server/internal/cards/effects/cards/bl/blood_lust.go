package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blood Lust — Instant {1}{R} (Legends, S82 OLD batch 871):
//
//	"If target creature has toughness 5 or greater, it gets +4/-4 until end of
//	 turn. Otherwise, it gets +4/-X until end of turn, where X is its toughness
//	 minus 1."
//
// The toughness is read as the spell resolves, through the layers: at 5 or more
// it loses 4; below that it loses all but 1, so it survives with toughness 1.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "55a253f9-f44d-4898-af83-fea68b7b279d",
		Name:         "Blood Lust",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 4, 0)), game.AnswerPump),
		OnResolve:    effects.OldB871BloodLust,
	})
}
