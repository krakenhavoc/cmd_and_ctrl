package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Amulet of Kroog — Artifact {2} (Antiquities, S82 OLD batch 884, #5640):
//
//	"{2}, {T}: Prevent the next 1 damage that would be dealt to any target this
//	 turn."
//
// Benevolent Ancestor's one-point shield (CR 615.7) on any target, for {2} and a
// tap: a target gone by resolution gets no shield (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8eca999e-f7f8-4354-b419-2df4249c4361",
		Name:         "Amulet of Kroog",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}: Prevent the next 1 damage that would be dealt to any target this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Targets: effects.TargetAny(),
			Effect:  effects.PreventNextOneDamageToTheTarget("Amulet of Kroog"),
		}},
	})
}
