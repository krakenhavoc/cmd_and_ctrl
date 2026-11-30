package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aspect of Wolf — Enchantment — Aura {1}{G} (Limited Edition Alpha, S82 OLD batch 896, #5642):
//
//	"Enchant creature
//	 Enchanted creature gets +X/+Y, where X is half the number of Forests you control, rounded down,
//	 and Y is half the number of Forests you control, rounded up."
//
// A layer 7c modification counted as the layers are applied, over the Forests the Aura's
// controller controls, so it changes as lands come and go.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "77b7277d-90a1-4774-a998-8c35c3f94e4a",
		Name:         "Aspect of Wolf",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.S82OldB896AspectOfWolf()},
	})
}
