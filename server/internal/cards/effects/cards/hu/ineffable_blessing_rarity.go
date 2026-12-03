package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ineffable Blessing — Enchantment {1}{G} (Unstable's silver-bordered
// printing 113d, S82 gap7 f168, #6479):
//
//	"As this enchantment enters, choose a rarity.
//	 Whenever a creature you control with the chosen rarity enters, draw a
//	 card."
//
// The rarity is a fact of the entering creature's printing
// (game.PrintedFacts.Rarity, S7-10): common, uncommon, rare, mythic rare, or
// Scryfall's special and bonus. A creature with no printing, as a token has
// none, has no rarity.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "32ee8291-d3f8-4e5f-95f0-ad139fb0200f",
		Name:         "Ineffable Blessing",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEntersAsking("Ineffable Blessing — choose a rarity", effects.F168RarityOptions()),
		Triggered: []game.TriggeredAbility{
			effects.F168IneffableEnters("Ineffable Blessing — draw a card (a creature with the chosen rarity entered)",
				func(chosen string, c game.Card) bool { return effects.F168PrintedRarityIs(c, chosen) }),
		},
	})
}
