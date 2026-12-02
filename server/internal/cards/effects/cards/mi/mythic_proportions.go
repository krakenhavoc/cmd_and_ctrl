package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mythic Proportions — Enchantment — Aura {4}{G}{G}{G} (Onslaught, S82 gap batch
// d048, #5610):
//
//	"Enchant creature
//	 Enchanted creature gets +8/+8 and has trample."
//
// Rancor's two statics on the enchanted creature: a layer 7c +8/+8 (CR 613.4c) and a
// layer 6 trample grant, both following the attachment.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e03322a0-e477-4223-969e-27f6772e3d6d",
		Name:         "Mythic Proportions",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{
			effects.PumpAttached(8, 8),
			effects.GrantToAttached("trample"),
		},
	})
}
