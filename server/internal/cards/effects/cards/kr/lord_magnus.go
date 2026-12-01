package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lord Magnus — Legendary Creature — Human Druid {3}{G}{W}{W}, 4/3 (Legends, S82 OLD
// batch 875, #5639):
//
//	"First strike
//	 Creatures with plainswalk can be blocked as though they didn't have plainswalk.
//	 Creatures with forestwalk can be blocked as though they didn't have forestwalk."
//
// Quagmire's block rule (#6195, BlockableAsThoughNoLandwalk) for two walks at once:
// the attackers keep their keywords, and only the CR 702.14c evasion is waived.
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "59258149-1c18-421b-b940-d0aa29da572a",
		Name:            "Lord Magnus",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		BlockRules:      []game.BlockRule{effects.BlockableAsThoughNoLandwalk("plainswalk", "forestwalk")},
	})
}
