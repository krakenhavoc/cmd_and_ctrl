package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Watermarket — Land (Unstable, #6479 f157):
//
//	"{T}: Add {C}{C}. Spend this mana only to cast spells with watermarks."
//
// The restriction asks about the spell's printing (game.PrintedFacts.
// Watermark; game.ManaRestrictSpellWatermark): a card the deck importer gave
// no printing, an activation and a face-down spell are never "spells with
// watermarks".
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "84d89a3d-4b28-4e19-8298-737ec6a06238",
		Name:         "Watermarket",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Produced:     "{C}{C}",
			Label:        "Add {C}{C}. Spend this mana only to cast spells with watermarks",
			Restrictions: []string{effects.ManaRestrictCast, game.ManaRestrictSpellWatermark},
		}},
	})
}
