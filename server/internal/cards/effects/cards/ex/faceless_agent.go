package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Faceless Agent — Creature — Shapeshifter {3}, 2/2 (Jumpstart:
// Historic Horizons, S82 GAP7 batch f105, #6479):
//
//	"Changeling
//	 When Faceless Agent enters the battlefield, seek a creature card of the
//	 most prevalent creature type in your library."
//
// Changeling is the engine keyword. The seek is SeekMostPrevalentCreatureType
// (s82_gap7_f105_helpers.go, seam S7-03).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "21bafaa9-2b0d-489d-927a-595b7a4ae6fd",
		Name:            "Faceless Agent",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"changeling"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Faceless Agent — seek a creature card of the most prevalent creature type in your library",
				effects.Do(effects.SeekMostPrevalentCreatureType{})),
		},
	})
}
