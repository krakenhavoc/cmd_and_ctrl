package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Durkwood Tracker — Creature — Giant {4}{G}, 4/3 (Time Spiral, S82 OLD gap
// batch d095, #5596):
//
//	"{1}{G}, {T}: If this creature is on the battlefield, it deals damage equal
//	 to its power to target attacking creature. That creature deals damage equal
//	 to its power to this creature."
//
// A two-way bite (OneSidedBite each way). The "if" is checked as the ability
// resolves: a Tracker that has left, or is a new object (CR 400.7), does and
// takes nothing. Each creature's power is read as it deals its damage, so the
// second blow sees any change the first one made, and the attacker is judged
// again as a target (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9216c2e5-4cfe-4945-b45f-20a1e0d308a0",
		Name:         "Durkwood Tracker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{G}, {T}: If this creature is on the battlefield, it deals damage equal to its power to target attacking creature. That creature deals damage equal to its power to this creature.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{1}{G}"), effects.TapCost()),
			Targets: effects.TargetCreature("target attacking creature", effects.AttackingCreature()),
			Effect:  effects.OldD095DurkwoodTrackerFight,
		}},
	})
}
