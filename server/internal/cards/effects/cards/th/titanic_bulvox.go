package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Titanic Bulvox — Creature — Beast {6}{G}{G}, 7/4 (Scourge, S82 gap batch
// d030, #5608):
//
//	"Trample
//	 Morph {4}{G}{G}{G}"
//
// Whip-Spine Drake's shape: a keyword and a morph declaration (CR 702.37a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "2cc63297-7eb9-422e-838c-a9260756d689",
		Name:             "Titanic Bulvox",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"trample"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{4}{G}{G}{G}")},
	})
}
