package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rakalite — Artifact {6} (Antiquities, S82 OLD batch 884, #5640):
//
//	"{2}: Prevent the next 1 damage that would be dealt to any target this turn.
//	 Return this artifact to its owner's hand at the beginning of the next end
//	 step."
//
// Benevolent Ancestor's one-point shield on the target (CR 615.7), and a delayed
// trigger that returns the Rakalite that activated the ability, only while it is
// still that object on the battlefield (CR 603.7c). If the target is gone as the
// ability resolves, nothing happens at all, the return included (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "193c1671-328e-4f9c-836e-055f46c3aab0",
		Name:         "Rakalite",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: Prevent the next 1 damage that would be dealt to any target this turn. Return this artifact to its owner's hand at the beginning of the next end step.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.ManaCost("{2}"),
			Targets: effects.TargetAny(),
			Effect:  effects.OldB884RakaliteReturns,
		}},
	})
}
