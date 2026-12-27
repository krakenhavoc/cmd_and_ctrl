package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Delay — Instant {1}{U} (Secret Lair Drop):
//
//	"Counter target spell. If the spell is countered this way, exile it with
//	 three time counters on it instead of putting it into its owner's graveyard.
//	 If it doesn't have suspend, it gains suspend."
//
// Dissipate's counter, with the spell sent to exile in place of the graveyard
// (CounterTarget.Dest). A spell that can't be countered stays on the stack and
// is not exiled; one that did land in exile gets three time counters and, unless
// it has suspend, gains it (game.GainSuspendForEffect, CR 702.62a), so its owner
// casts it free from their upkeep when the last counter is gone. A copy of a
// spell ceases to exist and gets nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "983caa3f-7089-4e66-825d-4086a5adb9bb",
		Name:         "Delay",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			if err := (effects.CounterTarget{StackID: t.ID, Dest: game.ZoneRef{Kind: game.ZoneExile}}).Apply(ctx); err != nil {
				return err
			}
			return ctx.Game.GainSuspendForEffect(ctx.Controller(), t.ID, 3)
		},
	})
}
