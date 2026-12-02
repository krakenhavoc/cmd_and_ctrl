package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sphere of Law — Enchantment {3}{W} (Odyssey, #5613):
//
//	"If a red source would deal damage to you, prevent 2 of that damage."
//
// Sphere of Purity's prevention (CR 615.1a) on damage to the controller alone,
// by the source's color as the damage snapshotted it (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a8da7c57-c60f-42b1-b611-64a0a43295f2",
		Name:         "Sphere of Law",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OldD021PreventTwoFromColorToYou("R", "red", "Sphere of Law")},
	})
}
