package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tolaria — Legendary Land (Legends, S82 OLD batch 881, #5639):
//
//	"{T}: Add {U}.
//	 {T}: Target creature loses banding and all "bands with other"
//	 abilities until end of turn. Activate only during any upkeep step."
//
// The blue tap, and a tapped ability that strips banding from the target
// (losing banding takes every bands-with-other ability with it, CR 702.22b)
// in a layer-6 until-end-of-turn effect. The window is the upkeep step of
// any player's turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9879a4f3-3b9c-45cf-af03-7f2ae4c689b4",
		Name:         "Tolaria",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{U}",
			Label:    "Add {U}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:     "{T}: Target creature loses banding and all \"bands with other\" abilities until end of turn. Activate only during any upkeep step.",
			Purpose:   effects.ForTargets(effects.HarmUntilEOT(0, 0, 0)),
			Cost:      effects.TapCost(),
			Targets:   effects.TargetCreature("target creature"),
			Condition: effects.OldB881DuringAnyUpkeep(),
			Effect:    effects.OldB881TargetLosesBanding("Tolaria — loses banding"),
		}},
	})
}
