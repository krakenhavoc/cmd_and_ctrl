package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Militant Monk — Creature — Human Monk Cleric {1}{W}{W}, 2/1 (Torment, S82 gap
// d004, #5612):
//
//	"Vigilance
//	 {T}: Prevent the next 1 damage that would be dealt to any target this turn."
//
// Orim, Samite Healer's tap shield at one damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "29c0a904-43e3-44c3-8e00-deea523de8eb",
		Name:            "Militant Monk",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Prevent the next 1 damage that would be dealt to any target this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.TapCost(),
			Targets: effects.TargetAny(),
			Effect:  effects.PreventNextOneDamageToTheTarget("Militant Monk"),
		}},
	})
}
