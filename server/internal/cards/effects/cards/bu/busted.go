package cardsbu

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Busted! — Instant {1}{U} (Unfinity, #6479 f158):
//
//	"Counter target spell unless its controller pays {X}, where X is the
//	 number of words in the name with the most words among permanents you
//	 control."
//
// X is read as the spell resolves, from the names the layers give the
// permanents you control; a hyphenated word is one word. With no permanent, or
// none with a name, X is 0 and there is nothing to pay.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "69671d09-fbb6-4b85-a3d1-e9e52253ef6a",
		Name:         "Busted!",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok {
				return nil
			}
			x := effects.F158MostWordsAmongYourPermanents(ctx.Game, ctx.Controller())
			if x <= 0 {
				return nil
			}
			cost := "{" + strconv.Itoa(x) + "}"
			return effects.CounterUnlessPaid{
				StackID:  t.ID,
				Cost:     cost,
				Question: "Busted! — pay " + cost + " or your spell is countered",
			}.Apply(ctx)
		},
	})
}
