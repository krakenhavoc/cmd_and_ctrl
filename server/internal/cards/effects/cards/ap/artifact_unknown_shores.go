package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Artifact Unknown Shores — Artifact Land (Unknown Event, S82 gap batch f051,
// #6479):
//
//	"{T}: Add {C}.
//	 {1}, {T}: Add one mana of any color."
//
// Unknown Shores's two mana abilities on an artifact land: the first free of
// the painland's damage, the second any one color for {1} (CR 605.1a). The
// types come from the printed type line, not the entry.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d41a54ec-7bf0-4053-8d59-9bce9e6dbbb5",
		Name:         "Artifact Unknown Shores",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			effects.PainlessColorless(),
			{
				Cost:     effects.ManaAbilityCost{Mana: "{1}", Tap: true},
				Produced: "{W|U|B|R|G}",
				Label:    "{1}, {T}: Add one mana of any color",
			},
		},
	})
}
