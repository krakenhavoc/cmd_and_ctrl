package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Sledder — Creature — Goblin {R}, 1/1 (Onslaught):
//
//	"Sacrifice a Goblin: Target creature gets +1/+1 until end of turn."
//
// Mogg Raider's ability: the Sledder may sacrifice itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ae93292a-458a-441b-a7de-4b10f0d20cc0",
		Name:         "Goblin Sledder",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice a Goblin: Target creature gets +1/+1 until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 1, 1)),
			Cost:    effects.B25SacrificeAGoblin(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.BoostTargetUntilEOT("Goblin Sledder — +1/+1 until end of turn", 1, 1),
		}},
	})
}
