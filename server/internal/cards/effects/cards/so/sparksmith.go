package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sparksmith — Creature — Goblin {1}{R}, 1/1 (Onslaught, S82, #5610):
//
//	"{T}: This creature deals X damage to target creature and X damage to you,
//	 where X is the number of Goblins on the battlefield."
//
// X is counted once as the ability resolves, over every Goblin whoever
// controls it (the Sparksmith included); the creature takes X if the target
// is still legal, and the controller takes X regardless (SparksmithDamage).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b27bc09a-ebea-498c-87f2-753852569a73",
		Name:         "Sparksmith",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals X damage to target creature and X damage to you, where X is the number of Goblins on the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.SparksmithDamage,
		}},
	})
}
