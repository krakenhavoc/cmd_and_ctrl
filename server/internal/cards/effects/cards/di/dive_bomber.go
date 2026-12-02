package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dive Bomber — Creature — Bird Soldier {3}{W}, 2/2 (Onslaught):
//
//	"Flying
//	 {T}, Sacrifice this creature: It deals 2 damage to target attacking or
//	 blocking creature."
//
// War-Torch Goblin's shape: the damage is dealt by the sacrificed creature
// as it last existed (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9c121cc4-1ef4-4b8c-bcb1-d3f56f576d84",
		Name:            "Dive Bomber",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this creature: It deals 2 damage to target attacking or blocking creature.",
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetCreature("target attacking or blocking creature", effects.AttackingOrBlocking()),
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 2)),
			Effect:  effects.DealDamageToTheTarget(2),
		}},
	})
}
