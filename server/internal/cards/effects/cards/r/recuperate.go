package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Recuperate — Instant {3}{W} (Scourge, S82 gap batch d029, #5608):
//
//	"Choose one —
//	 • You gain 6 life.
//	 • Prevent the next 6 damage that would be dealt to target creature this
//	 turn."
//
// Abuna's Chant's two modes at six, with no entwine.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "07d7f9d2-5414-4aaf-b6f2-1fedf16c3af7",
		Name:         "Recuperate",
		Purpose:      game.Purpose{Answers: game.AnswerPrevent},
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeDoing("You gain 6 life.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.GainLife{Amount: 6}.Apply(ctx)
				}),
			effects.ModeDoing("Prevent the next 6 damage that would be dealt to target creature this turn.",
				effects.TargetCreature("target creature"),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok {
						return nil
					}
					return effects.PreventNextDamage{
						Target: t.ID,
						Amount: 6,
						Label:  "Recuperate: prevent the next 6 damage",
					}.Apply(ctx)
				}),
		),
	})
}
