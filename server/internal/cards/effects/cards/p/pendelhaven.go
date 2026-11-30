package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pendelhaven — Legendary Land (Legends, S82 OLD batch 881, #5639):
//
//	"{T}: Add {G}.
//	 {T}: Target 1/1 creature gets +1/+2 until end of turn."
//
// The green tap, and Aegis of the Meek's pump without the mana: the target
// must be 1/1 as it is chosen and again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f70e72e1-9abe-485b-9fea-e8b35352f5b3",
		Name:         "Pendelhaven",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{G}",
			Label:    "Add {G}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target 1/1 creature gets +1/+2 until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 1, 2)),
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target 1/1 creature", effects.OldB834PowerToughness(1, 1)),
			Effect:  effects.OldB834TargetGets(1, 2, "Pendelhaven — +1/+2"),
		}},
	})
}
