package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Adherent's Heirloom — Artifact {3} (Alchemy: Lost Caverns of Ixalan,
// S82 GAP7 batch f107, #6479):
//
//	"When this artifact enters, seek a creature card of the most prevalent
//	 creature type in your library.
//	 {T}: Add one mana of any color. Spend this mana only to cast a creature
//	 spell."
//
// The seek is SeekMostPrevalentCreatureType (s82_gap7_f105_helpers.go, seam
// S7-03). The mana ability is Beastcaller Savant's: any one colour, only to
// cast a creature spell.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "62f01e1e-0d4b-4944-9aec-a5c90e9675e8",
		Name:         "Adherent's Heirloom",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Produced:     "{W|U|B|R|G}",
			Restrictions: []string{effects.ManaRestrictCast, effects.ManaRestrictType("Creature")},
			Label:        "Add one mana of any color. Spend this mana only to cast a creature spell",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Adherent's Heirloom — seek a creature card of the most prevalent creature type in your library",
				effects.Do(effects.SeekMostPrevalentCreatureType{})),
		},
	})
}
