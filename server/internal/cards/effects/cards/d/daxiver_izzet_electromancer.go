package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Daxiver, Izzet Electromancer — Legendary Creature — Goblin Wizard {1}{U}{R}, 2/4 (Unknown Event playtest, S8-14 #6479):
//
//	"Rulebreaker — If Daxiver, Izzet Electromancer is your Commander, you may include instant and sorcery cards of
//	 any color in your deck regardless of color identity.
//	 {T}: Add one mana of any color. Spend this mana only to cast instant and sorcery spells."
//
// The Rulebreaker line is a deck-construction rule (CR 903.3a), read off the
// oracle text by the lobby's deck checker (internal/deck,
// commander_deck_rules.go); in the game it does nothing. The mana ability is
// Paradigm Shifter's restriction on one mana of any color.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1a77d08b-c876-468f-84e4-1669bec2676a",
		Name:         "Daxiver, Izzet Electromancer",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|R|G}",
			Label:    "{T}: Add one mana of any color. Spend this mana only to cast instant and sorcery spells",
			Restrictions: []string{
				effects.ManaRestrictCast,
				effects.ManaRestrictAnyType("Instant", "Sorcery"),
			},
		}},
	})
}
