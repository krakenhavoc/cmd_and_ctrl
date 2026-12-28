package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Alpha Status — Enchantment — Aura {2}{G} (Scourge, S82 older-set gap d025,
// #5608):
//
//	"Enchant creature
//	 Enchanted creature gets +2/+2 for each other creature on the
//	 battlefield that shares a creature type with it."
//
// Coat of Arms's count, read for the enchanted creature on every layer pass
// (so a creature that changes type moves the bonus), scaled by two.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "839fb071-6585-4f3e-a13e-1c14779b401a",
		Name:         "Alpha Status",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{{
			Label:     "Enchanted creature gets +2/+2 for each other creature on the battlefield that shares a creature type with it.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.AttachedToSource,
			Apply: func(c *game.Characteristic, host *game.Card, g *game.Game, source *game.Card) {
				n := effects.OldD025SharedCreatureTypeCount(g, source.Controller, host)
				c.Power += 2 * n
				c.Toughness += 2 * n
			},
		}},
	})
}
