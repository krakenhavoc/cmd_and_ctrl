package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Time Bends to My Will — Scheme (Duskmourn Commander, GAP7 batch f217, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, take an extra turn after this one.
//	 Skip the untap step of that turn."
//
// Savor the Moment's extra turn with the untap step skipped (CR 500.7,
// 500.11), taken by the archenemy.
//
// No simplification.
func init() {
	const name = "Time Bends to My Will"
	effects.Register(effects.Spec{
		OracleID:     "d899b1a6-8c85-4996-a4c3-13f939afa955",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{ExtraTurns: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — take an extra turn after this one; skip the untap step of that turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.TakeExtraTurn{
						SkipSteps: []game.Step{game.StepUntap},
						Label:     name + " — skip the untap step of that turn",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
