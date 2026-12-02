package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// White Knight — Creature — Human Knight {W}{W}, 2/2 (Magic 2011, #5579;
// also Magic 2010, #5585, and Alpha, #5642):
//
//	"First strike
//	 Protection from black"
//
// Black Knight's mirror: two printed keywords. Protection from black
// (CR 702.16) stops black spells and abilities from targeting it, black
// sources from damaging it, black Auras from enchanting it and black
// creatures from blocking it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ddb021df-ae4a-4ac1-8353-d0b375761714",
		Name:            "White Knight",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "protection from black"},
	})
}
