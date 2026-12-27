package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Life and Limb — Enchantment {3}{G} (Planar Chaos, #5595, S82 gap batch d083):
//
//	"All Forests and all Saprolings are 1/1 green Saproling creatures and Forest
//	 lands in addition to their other types. (They're affected by summoning
//	 sickness.)"
//
// Living Lands' and Kormus Bell's layered effects over the permanents that are
// Forests or Saprolings, whoever controls them: layer 4 adds the creature and
// land types and the Saproling and Forest subtypes (so a Saproling token is a
// Forest land that taps for {G}, CR 305.6), layer 5 makes them green, layer 7b
// sets 1/1. The two words are words of the card's text (CR 612.2), and the set
// affected is the same at every layer since neither condition is lost.
//
// No simplification.
func init() {
	affected := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.HasSubtype(source.TextSubtype("Forest")) || target.HasSubtype(source.TextSubtype("Saproling"))
	}
	effects.Register(effects.Spec{
		OracleID:     "d0d7250b-70d2-43f9-ae15-837227061ccb",
		Name:         "Life and Limb",
		Completeness: effects.CompletenessFull,
		Static: effects.OnePrintedEffect("All Forests and all Saprolings are 1/1 green Saproling creatures and Forest lands in addition to their other types.",
			game.StaticAbility{
				Label:     "All Forests and all Saprolings are Saproling creatures and Forest lands in addition to their other types.",
				Layer:     game.Layer4Type,
				AppliesTo: affected,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					effects.OldB643AddCreatureType(c, nil, nil, source)
					hasLand := false
					for _, t := range c.Types {
						if effects.EqualFoldASCIIEffects(t, "Land") {
							hasLand = true
						}
					}
					if !hasLand {
						c.Types = append(c.Types, "Land")
					}
					for _, want := range []string{source.TextSubtype("Saproling"), source.TextSubtype("Forest")} {
						found := false
						for _, st := range c.Subtypes {
							if st == want {
								found = true
							}
						}
						if !found {
							c.Subtypes = append(c.Subtypes, want)
						}
					}
				},
			},
			game.StaticAbility{
				Label:     "All Forests and all Saprolings are green.",
				Layer:     game.Layer5Color,
				AppliesTo: affected,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					c.Colors = []string{source.TextColor("G")}
				},
			},
			game.StaticAbility{
				Label:     "All Forests and all Saprolings are 1/1.",
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7B_Set,
				AppliesTo: affected,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power, c.Toughness = 1, 1
				},
			},
		),
	})
}
