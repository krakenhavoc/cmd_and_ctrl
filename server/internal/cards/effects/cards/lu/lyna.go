package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lyna — Vanguard (Vanguard series, hand +2, life -4):
//
//	"Creatures you control have shadow. (They can block and be blocked only by
//	 creatures with shadow.)"
//
// A layer 6 static of a vanguard, working from its owner's command zone (CR
// 902.7, ADR 0232), over the creatures its owner controls (CR 702.28). No
// simplification.
func init() {
	grant := effects.KeywordGrant(effects.CreaturesYouControl, "shadow")
	grant.Label = "Creatures you control have shadow."
	effects.Register(effects.Spec{
		OracleID:     "b193d5df-f649-46db-ab3f-d3a16c60ca21",
		Name:         "Lyna",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{grant},
	})
}
