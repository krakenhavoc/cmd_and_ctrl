package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// River's Favor — Enchantment — Aura {U} (Arena Beta, S82 gap7 f083, #6479):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+1."
//
// A plain +1/+1 on the enchanted creature, gone when the Aura leaves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0a576352-ed10-4a54-b886-d664432277c2",
		Name:         "River's Favor",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(1, 1)},
	})
}
