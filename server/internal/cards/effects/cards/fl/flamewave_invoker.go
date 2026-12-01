package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Flamewave Invoker — Creature — Goblin Mutant {2}{R}, 2/2 (Battlebond, S82 gap
// batch c009, #5529):
//
//	"{7}{R}: This creature deals 5 damage to target player or planeswalker."
//
// The target is chosen on activation and re-checked as the ability resolves
// (CR 608.2b); the Invoker is the damage source, by last-known information if
// it has left (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ee17706a-edc0-4301-8330-1da539679c7a",
		Name:         "Flamewave Invoker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{7}{R}: This creature deals 5 damage to target player or planeswalker.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.DamageToTarget(0, 5))},
			Cost:    effects.ManaCost("{7}{R}"),
			Targets: effects.TargetPlayerOrPlaneswalker(),
			Effect:  effects.DamageToFirstTarget(5),
		}},
	})
}
