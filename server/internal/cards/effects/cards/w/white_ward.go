package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// White Ward — Enchantment — Aura {W} (Limited Edition Alpha, S82 OLD batch 896, #5642):
//
//	"Enchant creature
//	 Enchanted creature has protection from white. This effect doesn't remove this Aura."
//
// A layer 6 protection instance minted with this Aura's own id (CR 702.16n), so the CR 704.5m
// check passes over it for this Aura alone: it stays attached, and falls off if the creature gets
// protection from white from anything else.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "860468b3-625a-4663-a5ae-336ae10fc7d0",
		Name:         "White Ward",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.S82OldB896ColorWard("W", "white")},
	})
}
