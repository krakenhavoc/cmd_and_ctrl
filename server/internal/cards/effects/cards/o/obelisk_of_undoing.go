package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Obelisk of Undoing — Artifact {1} (Antiquities, S82 OLD batch 884, #5640):
//
//	"{6}, {T}: Return target permanent you both own and control to your hand."
//
// The target is a permanent its controller both owns and controls, checked as the
// ability is announced and again as it resolves (CR 608.2b): a permanent that has
// changed hands since is not returned. A token goes to hand and ceases to exist
// (CR 111.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "299ea6dd-79eb-4c25-a05d-ff6fcad663cf",
		Name:         "Obelisk of Undoing",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{6}, {T}: Return target permanent you both own and control to your hand.",
			Cost:    effects.Plus(effects.ManaCost("{6}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target permanent you both own and control", effects.YouOwn(), effects.YouControl()),
			Effect:  effects.BounceTheTargetToHand,
		}},
	})
}
