package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Power Artifact — Enchantment — Aura {U}{U} (Antiquities, S82 OLD b887, #5640):
//
//	"Enchant artifact
//	 Enchanted artifact's activated abilities cost {2} less to activate. This effect can't reduce the
//	 mana in that cost to less than one mana."
//
// Training Grounds' reduction (generic mana only, never below one mana) scoped to the abilities of the
// permanent this Aura enchants, whoever activates them; an ability with no mana in its cost pays
// nothing less and the {T}-only abilities are untouched.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9a8c8d52-1701-4ae0-9d2d-cce4e476673b",
		Name:         "Power Artifact",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(effects.Artifact()),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		CostModifiers: []game.CostModifier{
			effects.KeepsOneMana(effects.ActivationCostsLess(2,
				"Enchanted artifact's activated abilities cost {2} less to activate. This effect can't reduce the mana in that cost to less than one mana.",
				effects.OldB887OfTheEnchantedArtifact())),
		},
	})
}
