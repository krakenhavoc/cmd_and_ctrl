package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Seton, Krosan Protector — Legendary Creature — Centaur Druid {G}{G}{G}, 2/2
// (Odyssey, S82 gap batch d020, #5613):
//
//	"Tap an untapped Druid you control: Add {G}."
//
// A mana ability (CR 605.1a) whose cost taps an untapped Druid, Seton herself
// included (she is a Druid). It is not the {T} symbol (CR 302.6), so a Druid that
// arrived this turn, and Seton herself, may pay it.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "48d9747f-f9eb-4f71-93c9-e5151a7ff3ea",
		Name:         "Seton, Krosan Protector",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{TapOthers: effects.TapAnUntapped("an untapped Druid you control", effects.HasSubtype("Druid")).TapOthers},
			Produced: "{G}",
			Label:    "Tap an untapped Druid you control: Add {G}.",
		}},
	})
}
