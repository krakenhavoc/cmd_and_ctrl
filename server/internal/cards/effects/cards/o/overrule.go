package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Overrule — Instant {X}{W}{U} (Dissension, S82 gap batch d073, #5598):
//
//	"Counter target spell unless its controller pays {X}. You gain X life."
//
// Mindswipe's pay-unless with X announced at the cast, then the life, gained
// whether or not the spell was countered (CR 608.2c: a separate instruction,
// not a rider on the payment). With the spell's one target illegal the whole
// spell does nothing, the life included (CR 608.2b). X = 0 pays nothing and
// gains nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID: "fa43d688-99de-4774-ac2d-2d01866eef58",
		Name:     "Overrule",
		// #7087: the life is the announced X.
		Purpose:      game.Purpose{Answers: game.AnswerRemove, GainLifeX: true, Targets: game.ForTargets(effects.CountersTarget(0))},
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				targets := ctx.LegalTargets()
				if len(targets) == 0 || ctx.X() <= 0 {
					return nil
				}
				x := strconv.Itoa(ctx.X())
				return effects.CounterUnlessPaid{
					StackID:  targets[0].ID,
					Cost:     "{" + x + "}",
					Question: "Overrule — pay {" + x + "} or your spell is countered",
				}.Apply(ctx)
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				// The target may have been countered by now, so it is not
				// re-checked: the whole spell was already refused if its one
				// target was illegal as it began to resolve (CR 608.2b).
				if ctx.X() <= 0 {
					return nil
				}
				return effects.GainLife{Player: ctx.Controller(), Amount: ctx.X()}.Apply(ctx)
			}),
		),
	})
}
