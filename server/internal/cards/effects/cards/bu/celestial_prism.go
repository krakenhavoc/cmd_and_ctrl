package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Celestial Prism — Artifact {3} (Limited Edition Alpha, S82 OLD b899, #5642):
//
//	"{2}, {T}: Add one mana of any color."
//
// A mana ability (CR 605.1a: no target, adds mana) whose cost is {2} and a
// tap, producing one mana of the player's choice, as Mystic Skull's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eb228a6c-bceb-45c3-a258-3f209682e1c6",
		Name:         "Celestial Prism",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true, Mana: "{2}"},
			Produced: "{W|U|B|R|G}",
			Label:    "{2}, {T}: Add one mana of any color.",
		}},
	})
}
