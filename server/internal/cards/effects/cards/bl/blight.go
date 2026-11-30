package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blight — Enchantment — Aura {B}{B} (Legends, S82 OLD batch 869):
//
//	"Enchant land
//	 When enchanted land becomes tapped, destroy it."
//
// Contaminated Ground's "becomes tapped" watch (for mana or any other reason,
// CR 701.26a), with a destroy in place of the life loss. The land that was
// tapped is the one destroyed (OldB606DestroyTheBlocker destroys the permanent
// the event names), and only while it is still on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "19066c43-eccd-461b-9695-c3fad95dc1da",
		Name:         "Blight",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventTapCard, game.EventAttack},
			AppliesTo: effects.EnchantedPermanentBecameTapped,
			Key:       "Blight — destroy the enchanted land",
			Effect:    effects.OldB606DestroyTheBlocker,
		}},
	})
}
