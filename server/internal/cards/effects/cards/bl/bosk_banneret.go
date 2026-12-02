package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bosk Banneret — Creature — Treefolk Shaman {1}{G}, 1/3 (Morningtide,
// #5592):
//
//	"Treefolk spells and Shaman spells you cast cost {1} less to cast."
//
// Ballyrush Banneret's discount with Treefolk and Shaman: one cost modifier
// (CR 601.2f) whose predicate takes a spell with either type, so a Treefolk
// Shaman spell is {1} cheaper, not {2}. It spends against generic mana only.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b84dedfd-4020-444f-ac5a-54c65c0d0378",
		Name:         "Bosk Banneret",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Treefolk spells and Shaman spells you cast cost {1} less to cast.",
				effects.YourSpell(), effects.SpellOfEitherCreatureType("Treefolk", "Shaman")),
		},
	})
}
