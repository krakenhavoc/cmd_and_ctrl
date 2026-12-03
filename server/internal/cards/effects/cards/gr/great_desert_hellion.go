package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Great Desert Hellion — Creature — Hellion {1}{B}{R}, 5/5 (Alchemy: The
// Brothers' War; S82 GAP7 batch f188, #6479):
//
//	"Starting intensity 1
//	 Menace
//	 At the beginning of your upkeep, sacrifice Great Desert Hellion unless
//	 you discard a card. If you discard a card this way, Great Desert
//	 Hellion intensifies by 1.
//	 When Great Desert Hellion leaves the battlefield, you may discard your
//	 hand. If you do, draw cards equal to Great Desert Hellion's intensity."
//
// Intensity is seam S7-14 (game/intensity.go). The upkeep trigger is
// Molten-Tail Masticore's discard-or-sacrifice; a discard intensifies the
// Hellion. The leave trigger's "you may" is Byway Barterer's (an empty
// hand may be discarded), and the draw reads the card's intensity
// wherever it went: an intensity is the card's.
//
// No simplification.
func init() {
	const name = "Great Desert Hellion"
	effects.Register(effects.Spec{
		OracleID:          "b78dd31f-cc1e-4e7e-8930-dd3378dcb772",
		Name:              name,
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(1),
		PrintedKeywords:   []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(name+" — sacrifice it unless you discard a card; if you discard, it intensifies by 1",
				effects.F188HellionUpkeep),
			effects.WhenThisLeaves(name+" — you may discard your hand; if you do, draw cards equal to its intensity",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: name + " — discard your hand? If you do, draw cards equal to its intensity.",
						YesLabel: "Discard and draw",
						NoLabel:  "Keep your hand",
						Then:     effects.F188HellionDiscardHand,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
