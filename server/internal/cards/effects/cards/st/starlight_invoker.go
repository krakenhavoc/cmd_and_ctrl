package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Starlight Invoker — Creature — Human Cleric Mutant {1}{W}, 1/3 (Legions, #5609):
//
//	"{7}{W}: You gain 5 life."
//
// A mana-only activated lifegain, with no timing restriction.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4d27a90b-dae4-48a0-9eb2-e199ff548867",
		Name:         "Starlight Invoker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{7}{W}: You gain 5 life.",
			Purpose: game.Purpose{LifeGain: 5, Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{7}{W}"),
			Effect:  effects.Do(effects.GainLife{Amount: 5}),
		}},
	})
}
