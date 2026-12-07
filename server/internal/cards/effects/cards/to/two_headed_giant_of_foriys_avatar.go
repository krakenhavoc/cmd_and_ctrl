package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Two-Headed Giant of Foriys Avatar — Vanguard (MTGO Vanguard, hand +1, life
// -4):
//
//	"Creatures you control have menace. (They can't be blocked except by two
//	 or more creatures.)
//	 Each creature you control can block an additional creature each combat."
//
// Two layer 6 statics of a vanguard, working from its owner's command zone (CR
// 902.7, ADR 0232), over the creatures its owner controls: menace (CR 702.111)
// and Foriysian Interceptor's extra block (CR 509.1a), each creature able to
// block one more attacker. No simplification.
func init() {
	menace := effects.KeywordGrant(effects.CreaturesYouControl, "menace")
	menace.Label = "Creatures you control have menace."
	extra := effects.CanBlockAdditional(effects.CreaturesYouControl, 1)
	extra.Label = "Each creature you control can block an additional creature each combat."
	effects.Register(effects.Spec{
		OracleID:     "6b4e6e53-d998-480e-bd2b-e0b89a6a5711",
		Name:         "Two-Headed Giant of Foriys Avatar",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{menace, extra},
	})
}
