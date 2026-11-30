package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ashnod's Transmogrant — Artifact {1} (Antiquities, S82 OLD b886, #5640):
//
//	"{T}, Sacrifice this artifact: Put a +1/+1 counter on target nonartifact creature. That creature
//	 becomes an artifact in addition to its other types."
//
// The target is a nonartifact creature when it is chosen and again as the ability resolves
// (CR 608.2b); the counter and the extra type are both for as long as it is that creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1a8072c9-e2b8-4173-af88-ed0dd64d10fe",
		Name:         "Ashnod's Transmogrant",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{T}, Sacrifice this artifact: Put a +1/+1 counter on target nonartifact creature. " +
				"That creature becomes an artifact in addition to its other types.",
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetCreature("target nonartifact creature", effects.Not(effects.Artifact())),
			Effect:  effects.OldB886TransmograntResolve,
		}},
	})
}
