package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Niall Silvain — Creature — Ouphe {G}{G}{G}, 2/2 (The Dark, S82 OLD b858, #5638):
//
//	"{G}{G}{G}{G}, {T}: Regenerate target creature."
//
// A regeneration shield (CR 701.19a) on the target creature as the ability resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9d2dd032-bcef-4d04-8836-1eaff1c56b98",
		Name:         "Niall Silvain",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{G}{G}{G}, {T}: Regenerate target creature.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.Plus(effects.ManaCost("{G}{G}{G}{G}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.RegenerateTheTargetPermanent,
		}},
	})
}
