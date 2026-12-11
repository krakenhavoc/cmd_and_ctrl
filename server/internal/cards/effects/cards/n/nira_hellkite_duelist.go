package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nira, Hellkite Duelist — Legendary Creature — Dragon {W}{U}{B}{R}{G},
// 6/6 (Unknown Event playtest, gap7 f045, #6479):
//
//	"Flash
//	 Flying, trample, haste
//	 When Nira, Hellkite Duelist enters, the next time you would lose the
//	 game this turn, instead draw three cards and your life total becomes 5."
//
// Stunning Reversal's one-shot replacement
// (Game.ReplaceNextLossThisTurnForEffect, #6244), registered as the
// trigger resolves; it outlives Nira (CR 611.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4fc8d905-8aeb-4a62-a99f-5d888da30f2f",
		Name:            "Nira, Hellkite Duelist",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying", "trample", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Nira, Hellkite Duelist — the next time you would lose the game this turn, instead draw three cards and your life total becomes 5",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					g.ReplaceNextLossThisTurnForEffect(ctx.Controller(), item.SourceCardID, 3, 5, "Nira, Hellkite Duelist — draw three cards and your life total becomes 5")
					return nil
				}),
		},
	})
}
