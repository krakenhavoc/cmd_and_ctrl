package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ineffable Blessing — Enchantment {1}{G} (Unstable's silver-bordered
// printing, #6479 f157), the flavor-text version:
//
//	"As this enchantment enters, choose Flavorful or Bland.
//	 • Flavorful — Whenever a creature you control with flavor text enters,
//	   draw a card.
//	 • Bland — Whenever a creature you control without flavor text enters,
//	   draw a card."
//
// An anchor-word card (ADR 0071): each bullet is a trigger gated on its word.
// Flavor text is a fact of the entering creature's printing
// (game.PrintedFacts.FlavorText); a creature with no printing, a token or a
// copy, has none and so is "without flavor text".
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c74f2cd8-e06d-4ceb-babd-f16864de57c8",
		Name:         "Ineffable Blessing",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEnters("Ineffable Blessing", "Flavorful", "Bland"),
		Triggered: []game.TriggeredAbility{
			effects.WhenChosen("Flavorful", effects.On(game.EventETB, effects.F157EnteredWithFlavorText(true),
				"Ineffable Blessing — draw a card (a creature with flavor text entered)", effects.Do(effects.DrawCards{N: 1}))),
			effects.WhenChosen("Bland", effects.On(game.EventETB, effects.F157EnteredWithFlavorText(false),
				"Ineffable Blessing — draw a card (a creature without flavor text entered)", effects.Do(effects.DrawCards{N: 1}))),
		},
	})
}
