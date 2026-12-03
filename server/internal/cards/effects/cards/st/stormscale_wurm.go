package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stormscale Wurm — {4}{G}{G} Creature — Wurm 6/6 (Unknown Event, S82 gap7
// f070, #6479):
//
//	"Trample
//	 Other Wurms you control get +1/+1.
//	 Storm (When you cast this spell, copy it for each spell cast before it
//	 this turn. The copies become tokens.)"
//
// The shared Storm trigger (CR 702.40), a Wurm lord and trample.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4f7e67ac-4e02-4d0c-aca0-3405bf4b1c04",
		Name:            "Stormscale Wurm",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Static:          []game.StaticAbility{effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Wurm"}, Others: true, YoursOnly: true}, 1, 1)},
		Triggered:       []game.TriggeredAbility{effects.Storm()},
	})
}
