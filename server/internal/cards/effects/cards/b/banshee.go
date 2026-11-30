package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Banshee — Creature — Spirit {2}{B}{B}, 0/1 (The Dark, S82 OLD b857, #5638):
//
//	"{X}, {T}: This creature deals half X damage, rounded down, to any target, and half X
//	 damage, rounded up, to you."
//
// The announced X is read as the ability resolves (CR 107.3k); both halves are one damage event
// (CR 120.2), and a target that is no longer legal is not dealt its half while yours still is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "438546b8-0b67-4bec-a43b-f2fc7449c90e",
		Name:         "Banshee",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, {T}: This creature deals half X damage, rounded down, to any target, and half X damage, rounded up, to you.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{X}"), effects.TapCost()),
			Targets: effects.TargetAny(),
			Effect:  effects.OldB857TargetAndYou(effects.OldB857HalfXDown, effects.OldB857HalfXUp),
		}},
	})
}
