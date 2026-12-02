package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Taskmaster — Creature — Goblin {R}, 1/1 (Onslaught):
//
//	"{1}{R}: Target Goblin creature gets +1/+0 until end of turn.
//	 Morph {R}"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "64fddd5e-06e4-4d54-9ea6-0c9b82f3b153",
		Name:             "Goblin Taskmaster",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{R}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}: Target Goblin creature gets +1/+0 until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 1, 0)),
			Cost:    effects.ManaCost("{1}{R}"),
			Targets: effects.TargetCreature("target Goblin creature", effects.OfCreatureType("Goblin")),
			Effect:  effects.BoostTargetUntilEOT("Goblin Taskmaster — +1/+0 until end of turn", 1, 0),
		}},
	})
}
