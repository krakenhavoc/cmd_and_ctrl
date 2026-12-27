package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sage's Dousing — Kindred Instant — Wizard {2}{U} (Morningtide, #5592):
//
//	"Counter target spell unless its controller pays {3}. If you control a Wizard,
//	 draw a card."
//
// Condescend's pay-unless at a fixed {3} (the spell's controller is asked, CR
// 701.6), then Mana Sculpt's Wizard test as the spell resolves (MorDrawIfYouControlAWizard,
// the type read through the effective subtypes so a changeling counts). The draw
// does not depend on whether the payment was made. With the one target illegal as
// this resolves the whole spell does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "374f550a-a761-4994-a4aa-b05a2ec415de",
		Name:         "Sage's Dousing",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			targets := ctx.LegalTargets()
			if len(targets) == 0 {
				return nil
			}
			if err := (effects.CounterUnlessPaid{
				StackID:  targets[0].ID,
				Cost:     "{3}",
				Question: "Sage's Dousing — pay {3} or your spell is countered",
			}).Apply(ctx); err != nil {
				return err
			}
			return effects.MorDrawIfYouControlAWizard(ctx)
		},
	})
}
