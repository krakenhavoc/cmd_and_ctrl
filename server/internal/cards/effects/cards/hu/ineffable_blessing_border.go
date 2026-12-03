package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ineffable Blessing — Enchantment {1}{G} (Unstable's silver-bordered
// printing, #6479 f157), the border version:
//
//	"As this enchantment enters, choose white-bordered or silver-bordered.
//	 Whenever a creature you control with the chosen border enters, draw a
//	 card."
//
// The choice is an as-enters option pick. The border is a fact of the
// entering creature's printing (game.PrintedFacts.BorderColor); a creature
// with no printing, as a token has none, has neither border. The border is
// read as the creature enters, and the source itself is never a creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b918fee5-8602-4c1a-a802-19c5f1a0aa81",
		Name:         "Ineffable Blessing",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEnters("Ineffable Blessing", "white-bordered", "silver-bordered"),
		Triggered: []game.TriggeredAbility{
			effects.F157IneffableBorder("Ineffable Blessing — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
