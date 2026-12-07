package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Takara — Vanguard (Vanguard, hand +3, life -8):
//
//	"Sacrifice a creature: Takara deals 1 damage to any target."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "426832e8-c95a-4666-91e8-9df8dc2ef1b9",
		Name:         "Takara",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice a creature: Takara deals 1 damage to any target.",
			Zones:   effects.VanguardZone,
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
			Cost:    effects.SacrificeACreature(),
			Targets: effects.TargetAny(),
			Effect:  effects.DealDamageToTheTarget(1),
		}},
	})
}
