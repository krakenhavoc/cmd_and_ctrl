package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kudzu — Enchantment — Aura {1}{G}{G} (Limited Edition Alpha, S82 OLD batch 895, #5642):
//
//	"Enchant land
//	 When enchanted land becomes tapped, destroy it. That land's controller may attach this Aura to a
//	 land of their choice."
//
// Spreading Algae's trigger (tapping by any means, attacking included). As it resolves the land is
// destroyed, then its controller, read before the destruction, picks any land on the battlefield or
// none, and the Aura moves to it (CR 303.4f) before state-based actions would put it into the
// graveyard. An Aura that can't enchant the pick, or a pick the controller declines, stays
// unattached and goes to the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "51ca5965-ae39-4e51-8948-9a230a03f906",
		Name:         "Kudzu",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventTapCard, game.EventAttack},
			AppliesTo: effects.EnchantedPermanentBecameTapped,
			Key:       "Kudzu — destroy enchanted land; its controller may attach this Aura to a land of their choice",
			Effect:    effects.S82OldB895Kudzu,
		}},
	})
}
