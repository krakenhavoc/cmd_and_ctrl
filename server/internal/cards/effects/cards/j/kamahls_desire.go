package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kamahl's Desire — Enchantment — Aura {1}{R} (Odyssey, S82 gap batch d015,
// #5613):
//
//	"Enchant creature
//	 Enchanted creature has first strike.
//	 Threshold — Enchanted creature gets +3/+0 as long as there are seven or
//	 more cards in your graveyard."
//
// A keyword grant to the host (layer 6) and a layer 7c pump that applies only
// while the Aura's controller has seven cards in their graveyard, read live on
// every recompute.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6cbe54e0-5d62-4aad-ad9c-98b70defbf96",
		Name:         "Kamahl's Desire",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{
			effects.GrantToAttached("first strike"),
			effects.OldD015PumpAttachedAtThreshold(3, 0),
		},
	})
}
