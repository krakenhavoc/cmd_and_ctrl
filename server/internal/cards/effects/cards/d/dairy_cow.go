package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dairy Cow — Creature — Cow {G}, 2/1 (Mystery Booster 2, S82 gap batch d132,
// #5465):
//
//	"Grazing type (This creature enters the battlefield with five milk counters
//	 on it for each Forest and/or Plant you control.)"
//
// Grazing type is an entry replacement (CR 614.1c, 122.6): the count is taken as
// the Cow enters (it is not on the battlefield yet, so it counts nothing of its
// own), over permanents its controller controls that are a Forest or a Plant,
// each counted once even if it is both. Milk counters are a plain named counter
// kind with no rules of their own.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "00bc1215-553d-40ae-b0e6-681b2d289a0a",
		Name:         "Dairy Cow",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B19EntersWithCountersCounted("milk", func(g *game.Game, src *game.Card) int {
				n := 0
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller == src.Controller && (c.HasSubtype(src.TextSubtype("Forest")) || c.HasSubtype(src.TextSubtype("Plant"))) {
						n++
					}
				}
				return 5 * n
			}, "Dairy Cow: enters with five milk counters on it for each Forest and/or Plant you control"),
		},
	})
}
