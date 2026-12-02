package cardsch

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Clutch of Undeath — Enchantment — Aura {3}{B}{B} (Scourge, S82 older-set gap
// d026, #5608):
//
//	"Enchant creature
//	 Enchanted creature gets +3/+3 as long as it's a Zombie. Otherwise, it
//	 gets -3/-3."
//
// One layer 7c static that reads the host's creature types as the earlier
// layers left them this pass, so a creature that becomes (or stops being) a
// Zombie swings between the two. The type word is read off the Aura's text
// (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5a68c925-db79-44f2-a5c1-5a607298f6cf",
		Name:         "Clutch of Undeath",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static: []game.StaticAbility{{
			Label:     "Enchanted creature gets +3/+3 as long as it's a Zombie. Otherwise, it gets -3/-3.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.AttachedToSource,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				n := -3
				if slices.Contains(c.Subtypes, source.TextSubtype("Zombie")) {
					n = 3
				}
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}
