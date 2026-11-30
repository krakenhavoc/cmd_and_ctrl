package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Web — Enchantment — Aura {G} (Limited Edition Alpha, S82 OLD batch 895, #5642):
//
//	"Enchant creature
//	 Enchanted creature gets +0/+2 and has reach."
//
// A layer 7c modification and a layer 6 keyword, both following the Aura.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5aa12aff-db3c-4be5-822b-3afdf536b33e",
		Name:         "Web",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(0, 2), effects.GrantToAttached("reach")},
	})
}
