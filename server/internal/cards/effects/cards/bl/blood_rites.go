package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blood Rites — Enchantment {3}{R}{R} (Commander 2013, S82 gap batch c015,
// #5560):
//
//	"{1}{R}, Sacrifice a creature: This enchantment deals 2 damage to any
//	 target."
//
// Barrage of Expendables's shot at {1}{R} for 2: the enchantment is the
// damage's source and the creature is sacrificed as a cost, so a response
// cannot save it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "69757aaf-182e-41a0-a5b4-4404e4c81c45",
		Name:         "Blood Rites",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}, Sacrifice a creature: This enchantment deals 2 damage to any target.",
			Cost:    effects.Plus(effects.ManaCost("{1}{R}"), effects.SacrificeACreature()),
			Targets: effects.TargetAny(),
			Purpose: effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 2)), game.AnswerSacOutlet|game.AnswerRemove),
			Effect:  effects.DamageToFirstTarget(2),
		}},
	})
}
