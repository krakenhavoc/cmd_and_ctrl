package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gravel Slinger — Creature — Human Soldier {3}{W}, 1/3 (Onslaught):
//
//	"{T}: This creature deals 1 damage to target attacking or blocking
//	 creature.
//	 Morph {1}{W}"
//
// Dive Bomber's clause without the sacrifice: the Slinger stays to ping
// again.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "0aab31b7-7196-4843-b4f1-c15e9e05dd86",
		Name:             "Gravel Slinger",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{W}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals 1 damage to target attacking or blocking creature.",
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target attacking or blocking creature", effects.AttackingOrBlocking()),
			Effect:  effects.DealDamageToTheTarget(1),
		}},
	})
}
