package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Waste Land — Land (Mystery Booster 2 playtest, S82 gap7 batch f043, #6479):
//
//	"{T}: Add {C}.
//	 {T}, Sacrifice Waste Land: Destroy target nonbasic land. That land's controller creates a Wastes
//	 token. (It's a land with "{T}: Add {C}.")"
//
// Wasteland, with Beast Within's read-the-controller-first order for the token. The Wastes token is
// a land with a tap-for-{C} ability, not a basic land.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b19fdaa8-5063-4b87-8ad3-5581cc54e226",
		Name:         "Waste Land",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "Add {C}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice Waste Land: Destroy target nonbasic land. That land's controller creates a Wastes token.",
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetPermanent("target nonbasic land", effects.Land(), effects.B10NonbasicLand()),
			Effect:  effects.OldF043DestroyLandItsControllerCreatesWastes,
		}},
	})
}
