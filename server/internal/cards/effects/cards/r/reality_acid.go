package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reality Acid — Enchantment — Aura {2}{U} (Time Spiral, #5595, S82 gap batch
// d084):
//
//	"Enchant permanent
//	 Vanishing 3 (This Aura enters with three time counters on it. At the
//	 beginning of your upkeep, remove a time counter from it. When the last is
//	 removed, sacrifice it.)
//	 When this Aura leaves the battlefield, enchanted permanent's controller
//	 sacrifices it."
//
// Vanishing is Cmdr2B17Vanishing* (Deep Forest Hermit). The leaves trigger reads
// the permanent the Aura was attached to as it last existed (CR 608.2h) and
// sacrifices it, whoever controls it now; an Aura that left because its host
// did does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "232c297d-71b6-429f-99df-39a11dbcea40",
		Name:         "Reality Acid",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Replacements: []game.ReplacementEffect{effects.Cmdr2B17VanishingEntry(3)},
		Triggered: append(effects.Cmdr2B17VanishingTriggers(),
			effects.WhenThisLeaves("Reality Acid — enchanted permanent's controller sacrifices it", effects.SacrificeEnchantedOnLeave)),
	})
}
