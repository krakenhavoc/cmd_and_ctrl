package cardse

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Elvish Guidance — Enchantment — Aura {2}{G} (Onslaught):
//
//	"Enchant land
//	 Whenever enchanted land is tapped for mana, its controller adds an
//	 additional {G} for each Elf on the battlefield."
//
// Wild Growth's mana trigger with the amount counted as the mana is
// produced: one {G} per Elf (read through the Aura's text, CR 612.2),
// nothing with none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8d6b94d5-bb53-4941-8c6b-7ebef764c1ce",
		Name:         "Elvish Guidance",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		ManaTriggers: []game.ManaTrigger{
			effects.WheneverAttachedTapsForManaFunc("Elvish Guidance — add an additional {G} for each Elf on the battlefield",
				func(_ game.ManaProduced, source *game.Card, g *game.Game) string {
					elf := source.TextSubtype("Elf")
					n := effects.CmdrB5CountBattlefield(g, source.Controller, func(x game.Card) bool { return x.HasSubtype(elf) })
					return strings.Repeat("{G}", n)
				}),
		},
	})
}
