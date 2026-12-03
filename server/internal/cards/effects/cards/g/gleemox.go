package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gleemox — Artifact {0} (Magic Online promo):
//
//	"{T}: Add one mana of any color.
//	 This card is banned."
//
// A Mox that costs nothing. "This card is banned" is a statement about
// tournament legality, not a rule of the game: it is what keeps the card out
// of a legal deck, the same way the Casual: any card table option admits it,
// and has no effect on a game that contains it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "645f7a40-304d-4a7c-ab22-5043f5904716",
		Name:         "Gleemox",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|R|G}",
			Label:    "{T}: Add one mana of any color.",
		}},
	})
}
