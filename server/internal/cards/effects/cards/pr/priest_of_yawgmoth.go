package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Priest of Yawgmoth — Creature — Phyrexian Human Cleric {1}{B}, 1/2 (Antiquities,
// S82 OLD batch 884, #5640):
//
//	"{T}, Sacrifice an artifact: Add an amount of {B} equal to the sacrificed
//	 artifact's mana value."
//
// A mana ability (CR 605.1a) whose cost taps the Priest and sacrifices an artifact
// and whose output is read off the payment: Food Chain's shape, with the artifact
// read as it last existed on the battlefield (CR 608.2h), so a Treasure token (mana
// value 0) adds nothing and a copy of a spell counts its copied cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cb6465f9-dcf8-4258-aa18-661ad252b58b",
		Name:         "Priest of Yawgmoth",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{
				Tap:            true,
				SacrificeOther: effects.SacrificeN(1, "an artifact", effects.Artifact()).SacrificeOther,
			},
			ProducedForPaid: effects.OldB884ProducedPerSacrificedManaValue("B"),
			Label:           "{T}, Sacrifice an artifact: Add an amount of {B} equal to the sacrificed artifact's mana value",
			Answers:         game.AnswerSacOutlet,
		}},
	})
}
