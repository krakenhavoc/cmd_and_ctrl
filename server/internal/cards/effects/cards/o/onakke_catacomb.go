package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Onakke Catacomb — Plane — Shandalar (Planechase Anthology, S82 gap7, #6479):
//
//	"All creatures are black and have deathtouch.
//	 Whenever chaos ensues, creatures you control get +1/+0 and gain first strike
//	 until end of turn."
//
// A plane (ADR 0216 §6). The statics are Darkest Hour's color change (layer 5,
// CR 613.1e, the color word read through the source's text) and a layer-6
// deathtouch grant to every creature (CR 613.1f), read from the command zone
// while the plane is face up (CR 901.7). The chaos ability (CR 311.7) pumps and
// grants first strike to the creatures the planar controller controls as it
// resolves, a set fixed then (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "69f06edb-dade-4e94-b563-e36a05e567f0",
		Name:         "Onakke Catacomb",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Layer:     game.Layer5Color,
				Label:     "All creatures are black.",
				AppliesTo: effects.B29AllCreatures,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					c.Colors = []string{source.TextColor("B")}
				},
			},
			effects.KeywordGrant(effects.B29AllCreatures, "deathtouch"),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Onakke Catacomb — creatures you control get +1/+0 and gain first strike until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					yours := effects.And(effects.Creature(), effects.YouControl())
					if err := (effects.BoostUntilEOT{Match: yours, Power: 1, Label: "Onakke Catacomb — +1/+0"}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantKeywordUntilEOT{Match: yours, Keywords: []string{"first strike"}, Label: "Onakke Catacomb — first strike"}.Apply(ctx)
				}),
		},
	})
}
