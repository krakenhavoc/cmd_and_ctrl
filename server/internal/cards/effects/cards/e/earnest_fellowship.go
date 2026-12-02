package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Earnest Fellowship — Enchantment {1}{W} (Odyssey, S82 gap batch d013, #5613):
//
//	"Each creature has protection from each of its colors."
//
// Tam, Mindful First-Year's per-color grant over every creature: one
// protection-from-<color> per color the creature has at layer 6 (colors are
// settled at layer 5), so a colorless creature gets nothing, and a creature
// that changes color changes protection with it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "26f87a39-29ed-4649-b5d8-204f6a40a41d",
		Name:         "Earnest Fellowship",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.OldD013ProtectionFromEachOfItsColors("Each creature has protection from each of its colors."),
		},
	})
}
