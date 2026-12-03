package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Glistening Extractor — Artifact {2}{U}{B} (Alchemy: Phyrexia: All Will Be
// One, S82 GAP7 batch f110, #6479):
//
//	"Glistening Extractor enters with four oil counters on it.
//	 At the beginning of your upkeep, if there are one or more oil counters
//	 on Glistening Extractor, seek a card with mana value equal to the
//	 number of oil counters on Glistening Extractor, then remove an oil
//	 counter from Glistening Extractor."
//
// The intervening if (CR 603.4) is checked as it triggers and as it
// resolves; the seek reads the counters before one is removed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2e97e20a-502b-4e36-a3ae-bc0b77139651",
		Name:         "Glistening Extractor",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Replacements: []game.ReplacementEffect{effects.S82OneB12EntersWithOil(4, "Glistening Extractor enters with four oil counters on it")},
		Triggered: []game.TriggeredAbility{
			effects.S82F110GlisteningExtractorUpkeep("Glistening Extractor — seek a card with mana value equal to its oil counters, then remove an oil counter"),
		},
	})
}
