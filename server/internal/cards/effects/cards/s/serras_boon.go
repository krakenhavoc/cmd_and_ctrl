package cardss

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Serra's Boon — Enchantment — Aura {2}{W} (Time Spiral, #5595, S82 gap batch
// d084):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+2 as long as it's white. Otherwise, it gets
//	 -2/-1."
//
// Two layer 7c statics over the attached creature, one for each reading of the
// colour it has now (layer 5 has already applied, CR 613.1e): white gets +1/+2,
// anything else -2/-1.
//
// No simplification.
func init() {
	isWhite := func(target *game.Card, source *game.Card) bool {
		return slices.Contains(target.EffectiveColors(), source.TextColor("W"))
	}
	effects.Register(effects.Spec{
		OracleID:     "1521f26b-9972-4e95-9e14-3ccbb078a1c8",
		Name:         "Serra's Boon",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{
			{
				Label:    "Enchanted creature gets +1/+2 as long as it's white.",
				Layer:    game.Layer7PT,
				SubLayer: game.SubLayer7C_Modify,
				AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
					return effects.AttachedToSource(target, g, source) && isWhite(target, source)
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power++
					c.Toughness += 2
				},
			},
			{
				Label:    "Otherwise, enchanted creature gets -2/-1.",
				Layer:    game.Layer7PT,
				SubLayer: game.SubLayer7C_Modify,
				AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
					return effects.AttachedToSource(target, g, source) && !isWhite(target, source)
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power -= 2
					c.Toughness--
				},
			},
		},
	})
}
