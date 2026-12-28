package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sliver Legion — Legendary Creature — Sliver {W}{U}{B}{R}{G}, 7/7 (Secret Lair Drop):
//
//	"All Sliver creatures get +1/+1 for each other Sliver on the battlefield."
//
// A layer-7c bonus to every Sliver creature at the table (any player's, Sliver Legion
// included), counted live and per recipient: each gets +1/+1 for every Sliver permanent
// on the battlefield other than itself (Seven Dwarves' count, a changeling counts as a
// Sliver, a noncreature Sliver counts and gets nothing). "Sliver" is a word of this
// card's text (CR 612.2).
//
// No simplification.
func init() {
	filter := effects.TribeFilter{Tribes: []string{"Sliver"}}
	effects.Register(effects.Spec{
		OracleID:     "47657df2-0e58-46c8-87e2-cc752708a612",
		Name:         "Sliver Legion",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "All Sliver creatures get +1/+1 for each other Sliver on the battlefield.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: filter.Matches,
			Apply: func(c *game.Characteristic, target *game.Card, g *game.Game, source *game.Card) {
				word := source.TextSubtype("Sliver")
				n := 0
				for _, o := range g.BattlefieldCardsForEffect() {
					if !g.SeesForEffect(source.Controller, &o) {
						continue
					}
					if o.InstanceID != target.InstanceID && o.HasSubtype(word) {
						n++
					}
				}
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}
