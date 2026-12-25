package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gale Force — Sorcery {4}{G} (Champions of Kamigawa, #5603):
//
//	"Gale Force deals 5 damage to each creature with flying."
//
// Squall's one batch of damage from the spell (DamageEachMatching), to each
// creature that has flying through the layers as it resolves, at 5.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "337b0807-94cb-48d0-b752-61fbd05560e4",
		Name:         "Gale Force",
		Completeness: effects.CompletenessFull,
		// ADR 0126 §6: only creatures with flying.
		Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 5, Partial: true, OnlyKeyword: "flying"}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DamageEachMatching(ctx, effects.And(effects.Creature(), effects.HasKeyword("flying")), 5)
		},
	})
}
