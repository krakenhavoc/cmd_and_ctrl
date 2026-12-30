package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lock and Load — Sorcery {2}{U} (Outlaws of Thunder Junction Commander):
//
//	"Draw a card, then draw a card for each other instant and sorcery spell
//	 you've cast this turn.
//	 Plot {3}{U} (...)"
//
// The turn's cast tally counts Lock and Load itself (it is a sorcery that
// was cast, from the hand or from exile, before it resolves), so "each
// other" is the tally less one, and the draw is that many plus the first.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "9355db6e-d8eb-43be-9c1d-04f1806dc366",
		Name:           "Lock and Load",
		Completeness:   effects.CompletenessFull,
		Purpose:        game.Purpose{DrawsCounted: game.DrawCountOneAndOtherInstantsSorceries, Answers: game.AnswerValue},
		SpecialActions: []game.SpecialAction{effects.Plot("{3}{U}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			others := ctx.Game.CastTallyFor(item.Controller).InstantSorcery
			if !item.IsCopy {
				others-- // a copy was never cast (CR 707.10): every spell in the tally is another
			}
			return effects.DrawCards{Player: item.Controller, N: 1 + max(0, others)}.Apply(ctx)
		},
	})
}
