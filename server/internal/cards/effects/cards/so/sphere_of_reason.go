package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sphere of Reason — Enchantment {3}{W} (Odyssey, #5613):
//
//	"If a blue source would deal damage to you, prevent 2 of that damage."
//
// Sphere of Purity's prevention (CR 615.1a) on damage to the controller alone,
// by the source's color as the damage snapshotted it (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "de85c961-622d-4d70-8cd7-f722c1ac5ed1",
		Name:         "Sphere of Reason",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OldD021PreventTwoFromColorToYou("U", "blue", "Sphere of Reason")},
	})
}
