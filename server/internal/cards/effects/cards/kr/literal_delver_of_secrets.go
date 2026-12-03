package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Literal Delver of Secrets — Creature — Human Insect {5}{U}, 3/2 (Unknown Event
// playtest, gap7 f062, #6479):
//
//	"Delve (Each card you exile from your graveyard while casting this spell pays
//	 for 1 generic mana.)
//	 Flying"
//
// Delve is `Delve: true` (CR 702.66, ADR 0100) and flying a printed keyword.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "14fbd5af-5675-4809-8165-af8924a3f0e9",
		Name:            "Literal Delver of Secrets",
		Completeness:    effects.CompletenessFull,
		Delve:           true,
		PrintedKeywords: []string{"flying"},
	})
}
