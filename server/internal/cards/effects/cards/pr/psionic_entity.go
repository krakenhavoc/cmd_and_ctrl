package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Psionic Entity — Creature — Illusion {4}{U}, 2/2 (Legends, S82 OLD batch
// 867, #5639):
//
//	"{T}: This creature deals 2 damage to any target and 3 damage to itself."
//
// Psionic Sliver's ping, as its own ability: 2 damage to the target, then 3 to
// itself if it is still on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "37aae6d1-1de0-47d1-85dd-d4a6d9635c05",
		Name:         "Psionic Entity",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals 2 damage to any target and 3 damage to itself.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetAny(),
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 2)),
			Effect:  effects.TspB1PsionicPing,
		}},
	})
}
