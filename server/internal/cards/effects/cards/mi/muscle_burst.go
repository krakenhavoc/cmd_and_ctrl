package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Muscle Burst — Instant {1}{G} (Odyssey, S82 gap batch d017, #5613):
//
//	"Target creature gets +X/+X until end of turn, where X is 3 plus the
//	 number of cards named Muscle Burst in all graveyards."
//
// X is counted as the spell resolves, so Muscle Burst itself, still on the
// stack, is not counted.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "97487ea5-2bbd-4ef6-a870-7e9f2db5e5e0",
		Name:         "Muscle Burst",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 3, 3)), game.AnswerPump),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok {
				return nil
			}
			x := 3 + effects.OldD017NamedInAllGraveyards(ctx, "Muscle Burst")
			return effects.BoostUntilEOT{Target: t.ID, Power: x, Toughness: x, Label: "Muscle Burst — +X/+X"}.Apply(ctx)
		},
	})
}
