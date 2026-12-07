package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tax Keeper — Creature — Elf Advisor {1}{G}, 1/1 (Unknown Event, #6479):
//
//	"Tax Keeper gets +X/+X, where X is your highest commander tax among your
//	 commanders. (For example, if you've cast your one commander from your
//	 command zone twice, it gets +4/+4.)"
//
// A characteristic-modifying static at layer 7c, read live from its
// controller's commanders' casts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5544279d-362c-4eb2-a8bf-a8f9e766947e",
		Name:         "Tax Keeper",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "Tax Keeper gets +X/+X, where X is your highest commander tax among your commanders.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				x := effects.HighestCommanderTax(g, source.Controller)
				c.Power += x
				c.Toughness += x
			},
		}},
	})
}
