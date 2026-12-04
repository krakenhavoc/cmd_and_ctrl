package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kneel Before My Legions — Scheme (Duskmourn Commander, GAP7 batch f215,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, choose one —
//	 • Create a 4/4 colorless Scarecrow artifact creature token with
//	   vigilance.
//	 • Creatures you control get +3/+3 and gain vigilance and trample until
//	   end of turn."
//
// A modal triggered ability (CR 700.2, 603.3c): the mode is chosen as it is
// put on the stack. The second mode affects only the creatures the
// archenemy controls as it resolves (CR 611.2c).
//
// No simplification.
func init() {
	const name = "Kneel Before My Legions"
	effects.Register(effects.Spec{
		OracleID:     "db71864b-3659-462b-9b36-16cdc5114f7b",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.F215WithModes(effects.WhenYouSetThisSchemeInMotion(name+" — choose one",
				func(*game.Game, *game.StackItem) error { return nil }),
				effects.ChooseOne(
					effects.ModeDoing("Create a 4/4 colorless Scarecrow artifact creature token with vigilance.", nil,
						func(_ *game.StackItem, ctx *effects.Context, _ int) error {
							return effects.CreateToken{Template: effects.F215ScarecrowToken(), N: 1}.Apply(ctx)
						}),
					effects.ModeDoing("Creatures you control get +3/+3 and gain vigilance and trample until end of turn.", nil,
						func(_ *game.StackItem, ctx *effects.Context, _ int) error {
							return effects.UntilEndOfTurn(ctx, uuid.Nil, effects.And(effects.Creature(), effects.YouControl()),
								name+" — +3/+3, vigilance and trample until end of turn",
								game.ModifyPTMod(3, 3), game.AddKeywordsMod("vigilance", "trample"))
						}),
				)),
		},
	})
}
