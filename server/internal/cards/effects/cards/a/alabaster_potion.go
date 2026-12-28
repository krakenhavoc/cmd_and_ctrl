package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Alabaster Potion — Instant {X}{W}{W} (Legends, S82 OLD batch 880, #5639):
//
//	"Choose one —
//	 • Target player gains X life.
//	 • Prevent the next X damage that would be dealt to any target this turn."
//
// Healing Salve's two modes with X as the number: a player target for the life,
// any target for the charged shield (CR 615.7), each clause chosen as the spell
// is cast (CR 700.2a). An X of 0 does nothing. A target gone by resolution gets
// nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2fcca686-03c8-4407-9f9f-2b7462470044",
		Name:         "Alabaster Potion",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Target player gains X life.", effects.TargetPlayer("target player"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok || t.Kind != game.TargetPlayer || ctx.X() <= 0 {
						return nil
					}
					return effects.GainLife{Player: t.ID, Amount: ctx.X()}.Apply(ctx)
				}), effects.ForTargets(game.TargetPurpose{Slot: 0, LifeGainPerX: 1})),
			effects.ModeWithPurpose(effects.ModeDoing("Prevent the next X damage that would be dealt to any target this turn.", effects.TargetAny(),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok || ctx.X() <= 0 {
						return nil
					}
					return effects.PreventNextDamage{Target: t.ID, Amount: ctx.X(), Label: "Alabaster Potion: prevent the next X damage"}.Apply(ctx)
				}), game.Purpose{Answers: game.AnswerPrevent}),
		),
	})
}
