package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Divine Transformation — Enchantment — Aura {2}{W}{W} (Legends, S82 OLD batch 869):
//
//	"Enchant creature
//	 Enchanted creature gets +3/+3."
//
// A layer 7c pump on the host.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "292e7135-8804-43f2-a486-51ef97b83f77",
		Name:         "Divine Transformation",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(3, 3)},
	})
}
