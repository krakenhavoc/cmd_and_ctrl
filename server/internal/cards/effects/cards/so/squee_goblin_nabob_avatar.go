package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Squee, Goblin Nabob Avatar — Vanguard (MTGO Vanguard, hand +3, life -4):
//
//	"{1}: Prevent the next 1 damage that would be dealt to target creature
//	 you control this turn."
//
// An activated ability of a vanguard, activated from its owner's command zone
// (CR 902.7, ADR 0232): Squee's Toy's charged shield (CR 615.7), aimed at a
// creature its owner controls only. A target gone by resolution gets no shield
// (CR 608.2b). It can be activated again for another shield. No
// simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "78225f7c-c56b-464a-9e91-e1d798e3e678",
		Name:         "Squee, Goblin Nabob Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}: Prevent the next 1 damage that would be dealt to target creature you control this turn.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.ManaCost("{1}"),
			Targets: effects.TargetCreature("target creature you control", effects.YouControl()),
			Effect:  effects.PreventNextOneDamageToTheTarget("Squee, Goblin Nabob Avatar"),
		}},
	})
}
