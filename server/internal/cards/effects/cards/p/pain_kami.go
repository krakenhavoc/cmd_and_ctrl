package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pain Kami — Creature — Spirit {2}{R}, 2/2 (Champions of Kamigawa, S82 OLD gap
// batch d115, #5603):
//
//	"{X}{R}, Sacrifice this creature: It deals X damage to target creature."
//
// X is announced with the cost and the Kami is sacrificed as part of it (CR 602.2b),
// so the damage is dealt by the Kami as last known (CR 608.2h), to the target if it
// is still legal (OldB584SourceDealsXToTarget).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7d972a9b-86c4-4538-868b-4c64f0c80b1a",
		Name:         "Pain Kami",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}{R}, Sacrifice this creature: It deals X damage to target creature.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{X}{R}"), effects.SacrificeThis()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.OldB584SourceDealsXToTarget(),
		}},
	})
}
