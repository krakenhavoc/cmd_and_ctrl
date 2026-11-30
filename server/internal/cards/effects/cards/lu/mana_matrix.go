package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mana Matrix — Artifact {6} (Legends, S82 OLD batch 883, #5639):
//
//	"Instant and enchantment spells you cast cost {2} less to cast."
//
// A cost reduction of generic mana over the controller's instant and
// enchantment spells (CR 601.2f); it can't take the colored part of a cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "256cea34-4691-4367-a789-17d15460f664",
		Name:         "Mana Matrix",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(2, "Instant and enchantment spells you cast cost {2} less to cast.",
				effects.YourSpell(), effects.OldB883InstantOrEnchantmentSpell()),
		},
	})
}
