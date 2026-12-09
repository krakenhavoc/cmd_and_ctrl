package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Plagiarize — Instant {3}{U} (Torment, #5612):
//
//	"Until end of turn, if target player would draw a card, instead that
//	 player skips that draw and you draw a card."
//
// A timed draw replacement (CR 614.1b, 614.10) held as a scoped record
// (game.ModDrawsGoToController), so it outlives the spell and ends with the
// turn. Unlike Notion Thief's it has no exception for a first draw, and it
// is not spent: every draw the target would make this turn is skipped and
// the spell's controller draws a card in its place. The target is checked
// as the spell resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ba4f9450-d468-4686-9f48-00fa08c6ac52",
		Name:         "Plagiarize",
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetPlayer {
					continue
				}
				ctx.Game.DrawsGoToControllerForEffect(item.SourceCardID, item.Controller, t.ID, "Plagiarize: that player's draws are yours")
			}
			return nil
		},
	})
}
