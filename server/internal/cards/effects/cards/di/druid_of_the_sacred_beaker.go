package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Druid of the Sacred Beaker — Creature — Deer Bird Ape Druid {2}{G}, 2/2
// (Unstable, S82 gap7 f167, #6479):
//
//	"{T}: Add {G} for each Crossbreed Labs watermark among permanents you
//	 control."
//
// Each permanent you control whose printing has the Crossbreed Labs watermark
// (game.PrintedFacts.Watermark "crossbreedlabs", S7-10) is one watermark, the
// Druid's own included. The count is taken as the mana is added (CR 605.3b).
// A token or a copy has no printing and no watermark.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d5f24480-9a73-4d08-bef7-a7c398a7c5e6",
		Name:         "Druid of the Sacred Beaker",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{Tap: true},
			ProducedAmount: effects.ProducedPerPermanent("G", func(c game.Card) bool {
				return effects.F167WithWatermarkOf(c, "crossbreedlabs")
			}),
			Label: "Add {G} for each Crossbreed Labs watermark among permanents you control",
		}},
	})
}
