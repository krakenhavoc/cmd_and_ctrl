package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Seeker — Enchantment — Aura {2}{W}{W} (Legends, S82 OLD batch 870):
//
//	"Enchant creature
//	 Enchanted creature can't be blocked except by artifact creatures and/or
//	 white creatures."
//
// Invisibility's block rule on the attached creature, with the allowed blockers
// an artifact or a white creature (every blocker is a creature already).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ca00eb17-e5c3-42c8-a665-431f5f95b67f",
		Name:         "Seeker",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedExceptBy(effects.OnAttached(), effects.Or(effects.Artifact(), effects.OfColor("W")),
				"artifact creatures and/or white creatures"),
		},
	})
}
