package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Serra — Vanguard (Vanguard, hand +1, life +1):
//
//	"Creatures you control get +0/+2."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "afb96e29-17e2-4621-b563-8d06cb137e11",
		Name:         "Serra",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.TribalAnthem(effects.TribeFilter{YoursOnly: true}, 0, 2)},
	})
}
