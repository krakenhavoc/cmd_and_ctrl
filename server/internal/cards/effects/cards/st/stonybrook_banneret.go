package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stonybrook Banneret — Creature — Merfolk Wizard {1}{U}, 1/1:
//
//	"Islandwalk
//	 Merfolk spells and Wizard spells you cast cost {1} less to cast."
//
// One reduction (CR 601.2f) over the spells its controller casts that
// are Merfolk or Wizards. Islandwalk is printed data plus the engine's
// landwalk check (game/landwalk.go).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0d6202c7-b19c-429a-85c4-332024381dd7",
		Name:            "Stonybrook Banneret",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"islandwalk"},
		CostModifiers: []game.CostModifier{
			effects.DeclaresDiscount(effects.CostsLess(1, "Merfolk spells and Wizard spells you cast cost {1} less to cast.",
				effects.YourSpell(), effects.Cmdr2B05SpellOfAnyType("Merfolk", "Wizard")),
				game.SpellDiscount{Amount: 1, TypeWords: "Merfolk Wizard"}),
		},
	})
}
