package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cruel Cut — Instant {1}{B} (Arena Beta, S82 gap7 f083, #6479):
//
//	"Destroy target creature with power 2 or less."
//
// Bring Down's shape with the power bound reversed: the pick is a creature
// with power 2 or less (PowerLE), and one that has grown past 2 in response
// is an illegal target (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "39b7f3cc-e229-4cdf-9d85-db0b17203d7e",
		Name:         "Cruel Cut",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature with power 2 or less", effects.PowerLE(2)),
		OnResolve:    effects.DestroyTheTargetPermanent,
	})
}
