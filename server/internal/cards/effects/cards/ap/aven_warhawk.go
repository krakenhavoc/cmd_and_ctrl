package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aven Warhawk — Creature — Bird Soldier {4}{W}, 2/2 (Legions, S82 gap batch
// d031, #5609):
//
//	"Amplify 1 (As this creature enters, put a +1/+1 counter on it for each
//	 Bird and/or Soldier card you reveal in your hand.)
//	 Flying"
//
// Kilnmouth Dragon's amplify over two creature types (AmplifyAnyOf, CR 702.38a):
// each Bird or Soldier card revealed, or one that is both, is one card and one
// counter.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7d3e5d95-2658-4c1a-9ed3-df1f554d87ea",
		Name:            "Aven Warhawk",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Replacements:    []game.ReplacementEffect{effects.AmplifyAnyOf("Aven Warhawk", 1, "Bird", "Soldier")},
	})
}
