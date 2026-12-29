package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Strip Mine — Land (EDHREC rank 524):
//
//	"{T}: Add {C}.
//	 {T}, Sacrifice this land: Destroy target land."
//
// The land-destruction land. A tap-and-sacrifice activated ability
// with a land target clause; the cost is paid at announce, so the
// Mine is gone before the ability resolves and a response that
// saves the target leaves the Mine spent — as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d21a89eb-7c5b-459a-acc7-12b20b13bf79",
		Name:         "Strip Mine",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "Add {C}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this land: Destroy target land.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetPermanent("target land", effects.Land()),
			Effect:  effects.DestroyChosenPermanent,
		}},
	})
}
