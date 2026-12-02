package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vesper Ghoul — Creature — Zombie Druid {2}{B}, 1/1 (Dissension, S82 gap batch
// d076, #5598):
//
//	"{T}, Pay 1 life: Add one mana of any color."
//
// Blood Celebrant's mana ability with a tap in place of the {B}: the life is
// checked before anything is paid (CR 119.4), so at 0 life it can't be
// activated, and the tap needs the creature free of summoning sickness
// (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c45562ce-5d1a-4ad4-82f8-92199520ae87",
		Name:         "Vesper Ghoul",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true, Life: 1},
			Produced: "{W|U|B|R|G}",
			Label:    "{T}, Pay 1 life: Add one mana of any color.",
		}},
	})
}
