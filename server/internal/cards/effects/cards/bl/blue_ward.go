package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blue Ward — Enchantment — Aura {W} (Limited Edition Alpha, S82 OLD b897, #5642):
//
//	"Enchant creature
//	 Enchanted creature has protection from blue. This effect doesn't
//	 remove this Aura."
//
// Protection from blue is a layer 6 grant. The Aura is white, so protection
// from blue never makes it illegal to be attached (CR 702.16d), and the
// "doesn't remove this Aura" clause changes nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fc0bf1d0-46a2-4305-ab2e-466d79d60ab2",
		Name:         "Blue Ward",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("protection from blue")},
	})
}
