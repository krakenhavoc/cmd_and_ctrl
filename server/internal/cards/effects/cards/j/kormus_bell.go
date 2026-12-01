package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kormus Bell — Artifact {4} (Limited Edition Alpha, S82 OLD batch 906, #5642):
//
//	"All Swamps are 1/1 black creatures that are still lands."
//
// Living Lands' layers over every Swamp, with the colour: layer 4 adds the
// creature type and keeps every other type and subtype, layer 5 makes it black,
// and layer 7b sets the base power and toughness to 1/1, so counters and pumps
// still apply on top. "Swamp" and "black" are words of this card's text
// (CR 612.2); a land with the Swamp subtype counts, basic or not, whoever
// controls it. A Swamp that came under its controller's control this turn is
// summoning sick as any creature is (CR 302.6).
//
// No simplification.
func init() {
	allSwamps := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsLand() && source != nil && target.HasSubtype(source.TextSubtype("Swamp"))
	}
	effects.Register(effects.Spec{
		OracleID:     "d2d477a5-f055-4d47-a852-26e8239f2a01",
		Name:         "Kormus Bell",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Layer:     game.Layer4Type,
				AppliesTo: allSwamps,
				Apply:     effects.OldB643AddCreatureType,
			},
			{
				Layer:     game.Layer5Color,
				AppliesTo: allSwamps,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					c.Colors = []string{source.TextColor("B")}
				},
			},
			{
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7B_Set,
				AppliesTo: allSwamps,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power, c.Toughness = 1, 1
				},
			},
		},
	})
}
