package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ertai — Vanguard (Vanguard series, hand -1, life +4):
//
//	"Creatures you control have hexproof. (They can't be the targets of spells
//	 or abilities your opponents control.)"
//
// A layer 6 static of a vanguard, working from its owner's command zone (CR
// 902.7, ADR 0232), over the creatures its owner controls (CR 702.11b). No
// simplification.
func init() {
	grant := effects.KeywordGrant(effects.CreaturesYouControl, "hexproof")
	grant.Label = "Creatures you control have hexproof."
	effects.Register(effects.Spec{
		OracleID:     "51bee98e-b321-48cb-b8a2-c4ac7077b572",
		Name:         "Ertai",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{grant},
	})
}
