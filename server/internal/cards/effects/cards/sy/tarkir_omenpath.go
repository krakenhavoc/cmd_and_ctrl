package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tarkir Omenpath — Land (Unknown Event, S82 gap7 f071, #6479):
//
//	"{T}: Add {C}.
//	 {T}: Add one mana of any color. Spend this mana only to cast Omen spells.
//	 {1}, {T}: Add one mana of any color."
//
// Maelstrom of the Spirit Dragon's restricted any-colour ability (subtype
// Omen), beside a plain {C} and a paid any-colour one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "562a338f-867c-4dda-928d-248c905385b2",
		Name:         "Tarkir Omenpath",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			{Cost: effects.ManaAbilityCost{Tap: true}, Produced: "{C}", Label: "Add {C}"},
			{
				Cost:         effects.ManaAbilityCost{Tap: true},
				Produced:     "{W|U|B|R|G}",
				Label:        "Add one mana of any color. Spend this mana only to cast Omen spells.",
				Restrictions: []string{game.ManaRestrictCast, game.ManaRestrictSubtype("Omen")},
			},
			{
				Cost:     effects.ManaAbilityCost{Tap: true, Mana: "{1}"},
				Produced: "{W|U|B|R|G}",
				Label:    "{1}, {T}: Add one mana of any color.",
			},
		},
	})
}
