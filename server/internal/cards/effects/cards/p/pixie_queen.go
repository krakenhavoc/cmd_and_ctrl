package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pixie Queen — Creature — Faerie {2}{G}{G}, 1/1 (Legends, S82 OLD b865, #5639):
//
//	"Flying
//	 {G}{G}{G}, {T}: Target creature gains flying until end of turn."
//
// Advance Scout's targeted grant with flying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "38a7d4ef-d296-4896-9b6b-2fd3ad518243",
		Name:            "Pixie Queen",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{G}{G}, {T}: Target creature gains flying until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "flying")),
			Cost:    effects.Plus(effects.ManaCost("{G}{G}{G}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.NeoB07TargetGetsUntilEOT("Pixie Queen — flying until end of turn", 0, 0, "flying"),
		}},
	})
}
