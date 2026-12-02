package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Riptide Mangler — Creature — Beast {1}{U}, 0/3 (Legions, S82 OLD gap batch
// d036, #5609):
//
//	"{1}{U}: This creature's base power becomes equal to target creature's
//	 power. (This effect lasts indefinitely.)"
//
// The target's power is read as the ability resolves; the Mangler's base power is
// then that number for good (layer 7b, CR 613.4b), under any later pump or counter.
// A second activation sets it afresh. The effect follows the one object (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d5a4edda-fb04-43fa-8e0e-cc9f19b0776b",
		Name:         "Riptide Mangler",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{U}: This creature's base power becomes equal to target creature's power.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{1}{U}"),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.OldD036BasePowerBecomesTargetsPower,
		}},
	})
}
