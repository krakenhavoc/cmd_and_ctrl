package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cinder Elemental — Creature — Elemental {3}{R} 2/2 (Jumpstart, S82 older-set gap c006, #5510):
//
//	"{X}{R}, {T}, Sacrifice this creature: It deals X damage to any target."
//
// X is announced with the activation and read as the ability resolves. The
// sacrifice is a cost, so the Elemental is gone by resolution and is still the
// source of the damage as it last existed (CR 113.7a, 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "01805d0d-3a72-4d26-9475-3e68c278b7fe",
		Name:         "Cinder Elemental",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}{R}, {T}, Sacrifice this creature: It deals X damage to any target.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{X}{R}"), effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetAny(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.SourceDealsComputedDamageToEachLegalTarget(func(ctx *effects.Context) int { return ctx.X() })(g, item)
			},
		}},
	})
}
