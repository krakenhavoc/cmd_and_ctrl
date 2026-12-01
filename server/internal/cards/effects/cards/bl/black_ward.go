package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Black Ward — Enchantment — Aura {W} (Limited Edition Alpha, S82 OLD batch 896, #5642):
//
//	"Enchant creature
//	 Enchanted creature has protection from black. This effect doesn't remove this Aura."
//
// A layer 6 protection instance minted with this Aura's own id (CR 702.16n), so the CR 704.5m
// check passes over it for this Aura alone: it stays attached, and falls off if the creature gets
// protection from black from anything else.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7861ac9b-3024-4935-804c-2ca4c5a46bf4",
		Name:         "Black Ward",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.S82OldB896ColorWard("B", "black")},
	})
}
