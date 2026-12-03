package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Plot Armor — Enchantment — Aura {2}{G} (Unfinity, S82 f160, #6479):
//
//	"Enchant creature
//	 Enchanted creature gets +2/+2 and can't be blocked except by creatures
//	 with flavor text."
//
// Flavor text is a fact of the printing (game.PrintedFacts, S7-10): a
// creature with no printing, such as a token or a copy, has none and cannot
// block the enchanted creature.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "01518906-8435-4be1-9ff5-ca4994e21046",
		Name:         "Plot Armor",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpEnchantedCreature(2, 2)},
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedExceptBy(effects.OnAttached(), effects.WithFlavorText(), "creatures with flavor text"),
		},
	})
}
