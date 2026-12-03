package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Khod, Etlan Shiis Envoy — Legendary Creature — Homarid Warrior {2}{U}, 2/3
// (Mystery Booster 2 playtest, S82 gap7 f040, #6479):
//
//	"All lands are Islands in addition to their other types.
//	 Other Homarids, Camarids, Cephalids, Nautilids, and Merfolk you control get
//	 +1/+1."
//
// Urborg's layer-4 static with Island (every land at the table, the word read
// through the source's text), and a layer-7c anthem over five creature types for
// the other creatures its controller controls (Lord of Atlantis' shape with a
// tribe list).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "577e85a9-a24c-44f9-99dc-0a0533f5b032",
		Name:         "Khod, Etlan Shiis Envoy",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Layer: game.Layer4Type,
				Label: "All lands are Islands in addition to their other types.",
				AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
					return target.IsLand()
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					island := source.TextSubtype("Island")
					for _, st := range c.Subtypes {
						if st == island {
							return
						}
					}
					c.Subtypes = append(c.Subtypes, island)
				},
			},
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Homarid", "Camarid", "Cephalid", "Nautilid", "Merfolk"}, Others: true, YoursOnly: true}, 1, 1),
		},
	})
}
