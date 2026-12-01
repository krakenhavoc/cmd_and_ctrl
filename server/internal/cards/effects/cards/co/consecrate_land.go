package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Consecrate Land — Enchantment — Aura {W} (Limited Edition Alpha, S82 OLD batch 895, #5642):
//
//	"Enchant land
//	 Enchanted land has indestructible and can't be enchanted by other Auras."
//
// Indestructible follows the Aura (layer 6). The Aura carries the second half on itself
// (CR 303.4: other effects can limit what a permanent can be enchanted by): no other Aura may
// target the land or become attached to it, and one already there goes to the graveyard (#6203).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4627691c-4ed4-4add-9cc3-2e019be2f9fd",
		Name:         "Consecrate Land",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("indestructible"), effects.EnchantedCantBeEnchantedByOtherAuras()},
	})
}
