package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Relic Barrier — Artifact {2} (Legends, #5639):
//
//	"{T}: Tap target artifact."
//
// Auriok Transfixer's tapper without the mana: any artifact, an artifact
// creature, an opponent's or Relic Barrier itself included, through Staff of
// Domination's body (tapChosenPermanent).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "90cd8274-3f21-4b78-8910-dcaa5f8fe25d",
		Name:         "Relic Barrier",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Tap target artifact.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetPermanent("target artifact", effects.Artifact()),
			Effect:  effects.TapChosenPermanent,
		}},
	})
}
