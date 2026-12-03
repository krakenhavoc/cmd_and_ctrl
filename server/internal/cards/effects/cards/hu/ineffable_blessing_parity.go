package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ineffable Blessing — Enchantment {1}{G} (Unstable's silver-bordered
// printing 113e, S82 gap7 f168, #6479):
//
//	"As this enchantment enters, choose odd or even.
//	 Whenever a creature you control with a collector number of the chosen
//	 value enters, draw a card."
//
// The collector number is a fact of the entering creature's printing
// (game.PrintedFacts.CollectorNumber, S7-10), read by its number part: the
// leading digits, so "113e" is 113 and odd. A printing with no collector
// number, or one that does not start with a digit, is neither odd nor even,
// and a creature with no printing (a token, a copy) has none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ab5e118c-c385-48d0-8dc4-ac58662c11ca",
		Name:         "Ineffable Blessing",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEnters("Ineffable Blessing", "odd", "even"),
		Triggered: []game.TriggeredAbility{
			effects.F168IneffableEnters("Ineffable Blessing — draw a card (a creature with a collector number of the chosen value entered)",
				func(chosen string, c game.Card) bool { return effects.F168CollectorNumberIs(c, chosen) }),
		},
	})
}
