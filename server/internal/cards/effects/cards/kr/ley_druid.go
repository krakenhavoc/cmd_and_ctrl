package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ley Druid — Creature — Human Druid {2}{G}, 1/1 (Limited Edition Alpha, S82 OLD b899, #5642):
//
//	"{T}: Untap target land."
//
// Rustvine Cultivator's untap of a target land with a plain tap cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a4ae41c7-9631-407d-8fd3-04f403d940a8",
		Name:         "Ley Druid",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Untap target land.",
			Cost:    effects.TapCost(),
			Targets: effects.Beneficial(effects.TargetPermanent("target land", effects.Land())),
			Effect:  effects.UntapEachLegalTarget,
		}},
	})
}
