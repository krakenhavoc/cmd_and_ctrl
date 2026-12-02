package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sphere of Grace — Enchantment {3}{W} (Odyssey, #5613):
//
//	"If a black source would deal damage to you, prevent 2 of that damage."
//
// Sphere of Purity's prevention (CR 615.1a) on damage to the controller alone,
// by the source's color as the damage snapshotted it (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e45de1f7-ad45-494d-855e-3e11f109909d",
		Name:         "Sphere of Grace",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OldD021PreventTwoFromColorToYou("B", "black", "Sphere of Grace")},
	})
}
