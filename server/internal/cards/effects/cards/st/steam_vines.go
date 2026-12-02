package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Steam Vines — Enchantment — Aura {1}{R}{R} (Odyssey, #5613):
//
//	"Enchant land
//	 When enchanted land becomes tapped, destroy it and this Aura deals 1 damage
//	 to that land's controller. That player attaches this Aura to a land of their
//	 choice."
//
// Kudzu's trigger (tapping by any means, attacking included), with the Aura
// dealing 1 damage to the land's controller, read before the land is destroyed,
// and a choice that is not optional: that player picks a land on the battlefield
// the Aura can enchant, and the Aura moves to it (CR 303.4f) before state-based
// actions would put it into the graveyard. With no land left it stays
// unattached and goes to the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1e687c04-b573-425d-b2d1-0e0cbe02bb52",
		Name:         "Steam Vines",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventTapCard, game.EventAttack},
			AppliesTo: effects.EnchantedPermanentBecameTapped,
			Key:       "Steam Vines — destroy enchanted land and deal 1 damage to its controller; that player attaches this Aura to a land of their choice",
			Effect:    effects.OldD022SteamVines,
		}},
	})
}
