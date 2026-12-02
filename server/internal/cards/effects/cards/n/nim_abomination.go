package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nim Abomination — Creature — Zombie {2}{B}, 3/4 (Darksteel, S82 OLD gap batch
// d066, #5605):
//
//	"At the beginning of your end step, if this creature is untapped, you lose
//	 3 life."
//
// Reservoir Kraken's intervening "if this creature is untapped" (CR 603.4,
// checked as the trigger fires and again as it resolves) on Benthic Djinn's
// life loss at the controller's end step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b0713b1e-544d-4549-9371-61ac7f6c2a6a",
		Name:         "Nim Abomination",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{Name: "this creature is untapped", Test: func(ctx *effects.Context) bool {
				self, ok := ctx.SourcePermanent()
				return ok && !self.Tapped
			}}, effects.AtYourEndStep("Nim Abomination — you lose 3 life", effects.Do(effects.GainLife{Amount: -3}))),
		},
	})
}
