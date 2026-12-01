package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tracker — Creature — Human {2}{G}, 2/2 (The Dark, S82 OLD b857, #5638):
//
//	"{G}{G}, {T}: This creature deals damage equal to its power to target creature. That creature
//	 deals damage equal to its power to this creature."
//
// Karplusan Yeti's mutual blows (S82OldB432MutualDamage): not a fight; both amounts are read as
// the ability resolves and dealt as one damage event.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86260d53-a68e-43cb-88ba-6a97c0b2f4f4",
		Name:         "Tracker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{G}, {T}: This creature deals damage equal to its power to target creature. That creature deals damage equal to its power to this creature.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{G}{G}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.S82OldB432MutualDamage,
		}},
	})
}
