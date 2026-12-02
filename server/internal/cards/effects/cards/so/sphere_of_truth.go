package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sphere of Truth — Enchantment {3}{W} (Odyssey, #5613):
//
//	"If a white source would deal damage to you, prevent 2 of that damage."
//
// Sphere of Purity's prevention (CR 615.1a) on damage to the controller alone,
// by the source's color as the damage snapshotted it (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6325604-cdce-4872-af03-e436631004de",
		Name:         "Sphere of Truth",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OldD021PreventTwoFromColorToYou("W", "white", "Sphere of Truth")},
	})
}
