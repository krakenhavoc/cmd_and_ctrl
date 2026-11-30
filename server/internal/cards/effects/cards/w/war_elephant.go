package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// War Elephant — Creature — Elephant {3}{W}, 2/2 (Arabian Nights, S82 OLD
// batch 892, #5641):
//
//	"Trample; banding (Any creatures with banding, and up to one without, can
//	 attack in a band. Bands are blocked as a group. If any creatures with
//	 banding you control are blocking or being blocked by a creature, you divide
//	 that creature's combat damage, not its controller, among any of the
//	 creatures it's being blocked by or is blocking.)"
//
// Both keywords are the engine's (CR 702.19, 702.22).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2b7c9fe0-5a23-4172-b31f-b0d85cd465f6",
		Name:            "War Elephant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample", game.KeywordBanding},
	})
}
