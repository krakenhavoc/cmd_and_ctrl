package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Grapeshot Catapult — Artifact Creature — Construct {4}, 2/3 (Antiquities, S82 OLD b885, #5640):
//
//	"{T}: This creature deals 1 damage to target creature with flying."
//
// The target is judged on announce and again on resolution through the layers, so a creature that
// lost flying in response is an illegal target and the ability does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "23f73983-0337-4464-8817-5f7596d65b38",
		Name:         "Grapeshot Catapult",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals 1 damage to target creature with flying.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature with flying", effects.HasKeyword("flying")),
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
			Effect:  effects.SourceDealsDamageToEachLegalTarget(1),
		}},
	})
}
