package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kei Takahashi — Legendary Creature — Human Cleric {2}{G}{W}, 2/2 (Legends,
// S82 OLD b866, #5639):
//
//	"{T}: Prevent the next 2 damage that would be dealt to target creature
//	 this turn."
//
// The charged prevention shield (PreventNextDamage, CR 615.7) on the target
// creature, lasting until it is used up or the turn ends. A target gone by
// resolution gets no shield (CR 608.2b). A tap ability, so summoning
// sickness applies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f3229980-994e-4492-be98-267b781614c1",
		Name:         "Kei Takahashi",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Prevent the next 2 damage that would be dealt to target creature this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.PreventNextDamageToTheTarget("Kei Takahashi", 2),
		}},
	})
}
