package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crimson Manticore — Creature — Manticore {2}{R}{R}, 2/2 (Legends, S82 OLD
// batch 867, #5639):
//
//	"Flying
//	 {R}, {T}: This creature deals 1 damage to target attacking or blocking
//	 creature."
//
// Flying is printed. The target must be attacking or blocking as the ability
// is activated and again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "35d4e500-28c8-44c9-990f-3aa25ed5dd14",
		Name:            "Crimson Manticore",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}, {T}: This creature deals 1 damage to target attacking or blocking creature.",
			Cost:    effects.Plus(effects.ManaCost("{R}"), effects.TapCost()),
			Targets: effects.TargetCreature("target attacking or blocking creature", effects.AttackingOrBlocking()),
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
			Effect:  effects.SourceDealsDamageToEachLegalTarget(1),
		}},
	})
}
