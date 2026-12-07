package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Selenia — Vanguard (Vanguard, hand +1, life +7):
//
//	"Creatures you control have vigilance."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "927aeb03-6491-4c3f-b01b-2a96b0ce6707",
		Name:         "Selenia",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{YoursOnly: true}, "vigilance"),
		},
	})
}
