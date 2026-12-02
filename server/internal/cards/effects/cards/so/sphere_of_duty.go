package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sphere of Duty — Enchantment {3}{W} (Odyssey, #5613):
//
//	"If a green source would deal damage to you, prevent 2 of that damage."
//
// Sphere of Purity's prevention (CR 615.1a) on damage to the controller alone,
// by the source's color as the damage snapshotted it (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1612eef-5059-46fd-a5fd-c8ebf6779a6e",
		Name:         "Sphere of Duty",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OldD021PreventTwoFromColorToYou("G", "green", "Sphere of Duty")},
	})
}
