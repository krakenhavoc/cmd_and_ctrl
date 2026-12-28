package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Broken Dam — Sorcery {U}
// (Portal Three Kingdoms, #5622):
//
//	"Tap one or two target creatures without horsemanship."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "75fffc1b-db65-4c6b-9503-db50fccb837c",
		Name:         "Broken Dam",
		Purpose:      game.Purpose{Targets: game.ForTargets(effects.TapsTarget(0))},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("one or two target creatures without horsemanship", effects.WithoutKeyword("horsemanship")).WithCount(1, 2),
		OnResolve:    effects.ResolveSteps(effects.Instruction(effects.OldB711TapTheTargets)),
	})
}
