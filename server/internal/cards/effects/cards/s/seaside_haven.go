package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Seaside Haven — Land (Onslaught, S82, #5610):
//
//	"{T}: Add {C}.
//	 {W}{U}, {T}, Sacrifice a Bird: Draw a card."
//
// Academy Ruins's colourless mana ability and Cabal Archon's sacrifice cost
// over Birds. The Haven is not a Bird, so the sacrifice is always another
// permanent; the draw needs no target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4adc39dd-8de1-4298-947c-ff666ec3adeb",
		Name:         "Seaside Haven",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "Add {C}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}{U}, {T}, Sacrifice a Bird: Draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerSacOutlet},
			Cost: effects.Plus(effects.ManaCost("{W}{U}"), effects.TapCost(),
				game.AbilityCost{SacrificeOther: effects.SacrificeSpec("a Bird", effects.Subtype("Bird"))}),
			Effect: effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}
