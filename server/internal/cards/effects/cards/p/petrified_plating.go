package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Petrified Plating — Enchantment — Aura {2}{G} (Future Sight, #5594):
//
//	"Enchant creature
//	 Enchanted creature gets +2/+2.
//	 Suspend 2—{G} (Rather than cast this card from your hand, you may pay {G}
//	 and exile it with two time counters on it. At the beginning of your upkeep,
//	 remove a time counter. When the last is removed, you may cast it without
//	 paying its mana cost.)"
//
// Suspend is the engine's special action (CR 702.62); cast from exile for free
// the Aura chooses its creature as it is cast (CR 303.4a), like any Aura. The
// bonus is the layer 7c boost of the enchanted creature (Aerial Modification's
// shape).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "8ace3c6b-b2b3-4cd1-9828-dcb9ba5b71ae",
		Name:           "Petrified Plating",
		Completeness:   effects.CompletenessFull,
		Targets:        effects.EnchantCreature(),
		Purpose:        game.Purpose{Aura: game.AuraBenefit},
		SpecialActions: []game.SpecialAction{effects.Suspend(2, "{G}")},
		Static:         []game.StaticAbility{effects.PumpEnchantedCreature(2, 2)},
	})
}
