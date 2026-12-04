package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Warchief Avatar — Vanguard (MTGO Vanguard, hand +1, life +2):
//
//	"Attacking creatures you control get +1/+0."
//
// A static ability of a vanguard, which affects the game from its owner's
// command zone (CR 902.7, ADR 0232). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "94701ec4-4cd3-46cc-a2fc-7ab3642ed247",
		Name:         "Goblin Warchief Avatar",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.AttackingCreaturesYouControlGetPower(1)},
	})
}
