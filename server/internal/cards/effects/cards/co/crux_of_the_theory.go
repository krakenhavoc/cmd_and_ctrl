package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crux of the Theory — Enchantment {1}{U} (Alchemy: Reality Fracture, yfra;
// S82 GAP7 batch f193, #6479):
//
//	"When this enchantment enters, heist target opponent's library.
//	 Actualize — Whenever you cast a spell that isn't from your starting
//	 deck, empower Jace 2."
//
// The enters trigger heists (heist.go, S7-05). Actualize is S7-16's
// Actualize (S7-06's provenance); empower Jace is CR 701.71a's EmpowerJace.
// A card you cast after heisting it is another player's card, so it is not
// from your starting deck and empowers Jace.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9affc6ea-ee6b-46e4-9623-f90e7f5bf451",
		Name:         "Crux of the Theory",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Crux of the Theory — heist target opponent's library", effects.Do(effects.Heist{})),
				effects.HeistTargetOpponent(),
			),
			effects.Actualize("Crux of the Theory — empower Jace 2", effects.Do(effects.EmpowerJace{N: 2})),
		},
	})
}
