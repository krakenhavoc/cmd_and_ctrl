package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Maraxus — Vanguard (Vanguard series, hand +1, life +2):
//
//	"Creatures you control get +1/+0."
//
// A layer 7c static of a vanguard, working from its owner's command zone (CR
// 902.7, ADR 0232), over the creatures its owner controls. No simplification.
func init() {
	anthem := effects.B16Anthem(effects.CreaturesYouControl, 1, 0)
	anthem.Label = "Creatures you control get +1/+0."
	effects.Register(effects.Spec{
		OracleID:     "9d00fef4-d417-4c6d-87a0-88765c3d1e97",
		Name:         "Maraxus",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{anthem},
	})
}
