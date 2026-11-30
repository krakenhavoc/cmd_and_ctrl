package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Oasis — Land (Arabian Nights, S82 OLD batch 892, #5641):
//
//	"{T}: Prevent the next 1 damage that would be dealt to target creature this
//	 turn."
//
// Field Surgeon's one-damage shield (PreventNextOneDamageToTheTarget, CR 615.7),
// pinned to the target as the object it is now and ending at cleanup.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4533ce78-0594-4195-96fb-46cbadd0db69",
		Name:         "Oasis",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Prevent the next 1 damage that would be dealt to target creature this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.PreventNextOneDamageToTheTarget("Oasis"),
		}},
	})
}
