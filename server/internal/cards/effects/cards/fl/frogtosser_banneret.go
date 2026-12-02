package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Frogtosser Banneret — Creature — Goblin Rogue {1}{B}, 1/1 (Morningtide, #5592):
//
//	"Haste
//	 Goblin spells and Rogue spells you cast cost {1} less to cast."
//
// Ballyrush Banneret's discount with Goblin and Rogue: one cost modifier (CR
// 601.2f) whose predicate takes a spell with either type, so a Goblin Rogue
// spell is {1} cheaper, not {2}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "91ebedb5-cb5f-4c58-ad30-6c6b0a106aa0",
		Name:            "Frogtosser Banneret",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Goblin spells and Rogue spells you cast cost {1} less to cast.",
				effects.YourSpell(), effects.SpellOfEitherCreatureType("Goblin", "Rogue")),
		},
	})
}
