package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spectral Cloak — Enchantment — Aura {U}{U} (Legends, S82 OLD batch 870):
//
//	"Enchant creature
//	 Enchanted creature has shroud as long as it's untapped."
//
// Robe of Mirrors' shroud grant, kept only while the creature is untapped, read on
// every layer recompute.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fadfa9f9-d096-4083-8630-1c18928133ff",
		Name:         "Spectral Cloak",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttachedWhile(effects.OldB870UntappedHost, "shroud")},
	})
}
