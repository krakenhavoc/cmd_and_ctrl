package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rain of Blades — Instant {W} (Magic 2013, S82 OLD gap batch c017, #5568):
//
//	"Rain of Blades deals 1 damage to each attacking creature."
//
// Hail Storm's attacking-creature sweep for 1: every attacking creature
// counts whoever controls it, and the damage is one event (CR 615.8). It
// declares a damage sweep that spares everything that is not attacking
// (ADR 0126 §6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c7d398a4-0eb3-43cc-9952-35f3b791aa7a",
		Name:         "Rain of Blades",
		Completeness: effects.CompletenessFull,
		Purpose: game.Purpose{
			Answers: game.AnswerRemove,
			Sweep:   game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1, Partial: true},
		},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.DamageInstanceForEffect(func() error {
				return effects.DamageEachMatching(ctx, effects.AttackingCreature(), 1)
			})
		},
	})
}
