package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Anti-Magic Aura — Enchantment — Aura {2}{U} (Legends, S82 OLD batch 869):
//
//	"Enchant creature
//	 Enchanted creature can't be the target of spells and can't be enchanted by
//	 other Auras."
//
// Spectral Shield's spell-targeting bar (abilities still target it) and the
// #6203 rule that the host can't be enchanted by other Auras (CR 303.4c): the
// Aura carries it, so an Aura already there goes to the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6f78c1e2-e38f-431b-8864-8aad982e9912",
		Name:         "Anti-Magic Aura",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{
			effects.AttachedCantBeTargetedBySpells("Enchanted creature can't be the target of spells."),
			effects.EnchantedCantBeEnchantedByOtherAuras(),
		},
	})
}
