package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Red Priest of Yawgmoth — Artifact Creature — Phyrexian Cleric {1}{R}, 1/2
// (Unknown Event, S82 gap7 f067, #6479):
//
//	"{T}, Sacrifice an artifact: Add an amount of {R} equal to the sacrificed
//	 artifact's mana value."
//
// Priest of Yawgmoth's mana ability (CR 605.1a) with red mana: the output is
// read off the sacrificed artifact as it last existed (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "11bc7014-68d3-46e3-97cb-1f1b475e53af",
		Name:         "Red Priest of Yawgmoth",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{
				Tap:            true,
				SacrificeOther: effects.SacrificeN(1, "an artifact", effects.Artifact()).SacrificeOther,
			},
			ProducedForPaid: effects.OldB884ProducedPerSacrificedManaValue("R"),
			Label:           "{T}, Sacrifice an artifact: Add an amount of {R} equal to the sacrificed artifact's mana value",
			Answers:         game.AnswerSacOutlet,
		}},
	})
}
