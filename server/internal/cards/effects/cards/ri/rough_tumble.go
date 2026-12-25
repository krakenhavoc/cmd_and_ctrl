package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rough // Tumble — split card, oracle 5e2bf834-7f92-4da5-beac-0dad817dc233
// (Commander 2013, S82 gap batch c016, #5560):
//
//	Rough — Sorcery {1}{R}: "Rough deals 2 damage to each creature without
//	        flying."
//	Tumble — Sorcery {5}{R}: "Tumble deals 6 damage to each creature with
//	         flying."
//
// Both halves register as ADR 0034 faces (Rough under the bare oracle ID,
// Tumble under "#1"), as Turn // Burn does; neither has fuse, so one half is
// cast. Each is a sweep of one batch over the creatures matching as it
// resolves, flying read post-layer (Spitting Spider's read).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5e2bf834-7f92-4da5-beac-0dad817dc233",
		Name:         "Rough",
		Completeness: effects.CompletenessFull,
		// ADR 0126 §6: a creature with flying is spared.
		Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 2, Partial: true, SparesKeyword: "flying"}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DamageEachMatching(ctx, effects.And(effects.Creature(), effects.WithoutKeyword("flying")), 2)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "5e2bf834-7f92-4da5-beac-0dad817dc233#1",
		Name:         "Tumble",
		Completeness: effects.CompletenessFull,
		// ADR 0126 §6: only creatures with flying.
		Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 6, Partial: true, OnlyKeyword: "flying"}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DamageEachMatching(ctx, effects.And(effects.Creature(), effects.HasKeyword("flying")), 6)
		},
	})
}
