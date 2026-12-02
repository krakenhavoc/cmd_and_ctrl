package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Verdant Succession — Enchantment {4}{G} (Odyssey, #5613):
//
//	"Whenever a green nontoken creature dies, that creature's controller may search
//	 their library for a card with the same name as that creature, put it onto the
//	 battlefield, then shuffle."
//
// Remembrance's dies trigger over any player's green nontoken creature (green as
// it last existed, CR 603.10a), with the search made by the dead creature's
// controller as it last was, not the enchantment's, for a card with its name as
// it last existed, put onto the battlefield, then a shuffle.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1440ec54-067e-479b-9196-edf84534a04e",
		Name:         "Verdant Succession",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.On(game.EventLTB, effects.OldD023AGreenNontokenCreatureDied,
				"Verdant Succession — its controller may search for a card with the same name", effects.OldD023VerdantSuccession),
				game.Purpose{Tutors: 1, DeathPayoff: true}),
		},
	})
}
