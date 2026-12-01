package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Standing Stones — Artifact {3} (The Dark, S82 OLD b862, #5638):
//
//	"{1}, {T}, Pay 1 life: Add one mana of any color."
//
// A mana ability (CR 605.1a) whose cost holds a mana, the {T} and a life
// component (Blood Celebrant's shape): the life is checked before anything is
// paid (CR 119.4), so at 0 life it can't be activated.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2cc8c24f-cca8-462c-a5ad-1f8662e69a8a",
		Name:         "Standing Stones",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Mana: "{1}", Tap: true, Life: 1},
			Produced: "{W|U|B|R|G}",
			Label:    "{1}, {T}, Pay 1 life: Add one mana of any color.",
		}},
	})
}
