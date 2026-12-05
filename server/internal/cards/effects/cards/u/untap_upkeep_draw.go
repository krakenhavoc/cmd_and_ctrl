package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Untap, Upkeep, Draw — Sorcery {1}{U} (Unknown Event playtest, gap7 f181, #6479):
//
//	"Choose one —
//	 • After this phase, there is an additional untap step.
//	 • After this phase, there is an additional upkeep step.
//	 • After this phase, there is an additional draw step.
//	 Entwine {3} (Choose all of them if you pay the entwine cost.)"
//
// Each mode adds one phase holding only that step (CR 500.10,
// game.AddBeginningStepAfterThisPhaseForEffect). Entwined, the modes are carried out
// in printed order (CR 702.42b), so the untap phase is created first and the draw
// phase last, and the most recently created phase happens first (CR 500.8): the
// extra steps run draw, upkeep, untap.
//
// No simplification.
func init() {
	step := func(label string, s game.Step) game.ModeOption {
		return effects.ModeDoing(label, nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
			ctx.Game.AddBeginningStepAfterThisPhaseForEffect(ctx.Source(), s)
			return nil
		})
	}
	effects.Register(effects.Spec{
		OracleID:      "1924bedc-4885-4800-a0fe-d5d98acf63cb",
		Name:          "Untap, Upkeep, Draw",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.Entwine("{3}")},
		Modes: effects.Entwining(effects.ChooseOne(
			step("After this phase, there is an additional untap step.", game.StepUntap),
			step("After this phase, there is an additional upkeep step.", game.StepUpkeep),
			step("After this phase, there is an additional draw step.", game.StepDraw),
		)),
	})
}
