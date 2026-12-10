package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Squee — Vanguard (Vanguard, hand +3, life -4):
//
//	"Your opponents play with their hands revealed."
//
// A vanguard card in its owner's command zone (CR 902.7, ADR 0232).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "57bb0d6f-0b3b-4745-b430-7472ca36adf3",
		Name:          "Squee",
		Completeness:  effects.CompletenessFull,
		HandsRevealed: game.HandRevealOpponents,
	})
}
