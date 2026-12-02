package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nantuko Elder — Creature — Insect Druid {2}{G}, 1/2 (Odyssey, S82 gap batch
// d017, #5613):
//
//	"{T}: Add {C}{G}."
//
// One mana ability producing two mana at once, as Adarkar Unicorn's second row.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "001c233f-2959-479b-a82a-64a25ac60830",
		Name:         "Nantuko Elder",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}{G}",
			Label:    "{T}: Add {C}{G}.",
		}},
	})
}
