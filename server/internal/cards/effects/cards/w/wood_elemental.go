package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wood Elemental — Creature — Elemental {3}{G}, */* (Legends, S82 OLD batch 882, #5639):
//
//	"As this creature enters, sacrifice any number of untapped Forests.
//	 Wood Elemental's power and toughness are each equal to the number of
//	 Forests sacrificed as it entered."
//
// An as-enters replacement (CR 614.12) with the sacrifice inside it, as
// Dracoplasm's: the Forests go before the creature is on the battlefield, so
// their dies triggers fire and nothing can respond in between, and the creature
// arrives with its power and toughness already set to the number that really
// left (zero when none did, so it dies as a state-based action, CR 704.5f). Only
// untapped Forests are offered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2b6da458-e075-4696-a74f-c8846e0cc370",
		Name:         "Wood Elemental",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OldB882EntersSacrificingUntappedForests("Wood Elemental")},
	})
}
