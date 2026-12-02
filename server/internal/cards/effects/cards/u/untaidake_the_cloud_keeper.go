package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Untaidake, the Cloud Keeper — Legendary Land (Champions of Kamigawa, #5603):
//
//	"Untaidake enters tapped.
//	 {T}, Pay 2 life: Add {C}{C}. Spend this mana only to cast legendary
//	 spells."
//
// The life is a cost paid as the ability is activated (a total below 2 refuses
// it), and the mana carries Plaza of Heroes' cast-only legendary restriction.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "362f25a6-01ff-4c53-be52-c6346a9b0065",
		Name:         "Untaidake, the Cloud Keeper",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true, Life: 2},
			Produced: "{C}{C}",
			Label:    "Add {C}{C}. Spend this mana only to cast legendary spells.",
			Restrictions: []string{
				effects.ManaRestrictCast,
				effects.ManaRestrictSupertype("Legendary"),
			},
		}},
	})
}
