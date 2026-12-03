package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Enchanted Prairie — Enchantment Land (Mystery Booster 2 playtest, S82 gap7
// f038, #6479):
//
//	"Enchanted Prairie enters tapped.
//	 {T}: Add {W} or {U}."
//
// A tapped dual whose type line also makes it an enchantment.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "60b45aa2-42cb-4eda-bdd6-20128fb0c530",
		Name:         "Enchanted Prairie",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U}",
			Label:    "Add {W} or {U}",
		}},
	})
}
