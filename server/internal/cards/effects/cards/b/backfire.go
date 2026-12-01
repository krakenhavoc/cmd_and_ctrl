package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Backfire — Enchantment — Aura {U} (Legends, S82 OLD batch 870):
//
//	"Enchant creature
//	 Whenever enchanted creature deals damage to you, this Aura deals that much
//	 damage to that creature's controller."
//
// Binding Agony's reflected damage with Curiosity's source test: any damage the
// enchanted creature deals to the Aura's controller. "That much" and the
// creature's controller are recorded as the trigger goes on the stack, and the
// Aura is the source.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e04fa58e-be7a-4c9c-98d0-48241742a41b",
		Name:         "Backfire",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.OldB870Backfire("Backfire — that much damage to that creature's controller"),
		},
	})
}
