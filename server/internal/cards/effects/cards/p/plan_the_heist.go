package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Plan the Heist — {2}{U}{U} Sorcery:
//
//	"Surveil 3 if you have no cards in hand. Then draw three cards.
//	 Plot {3}{U} (You may pay {3}{U} and exile this card from your
//	 hand. Cast it as a sorcery on a later turn without paying its mana
//	 cost. Plot only as a sorcery.)"
//
// A plot proof card (#1342), and the one whose text rewards the
// keyword: plot it early, empty your hand, and cast it free later to
// surveil first. The hand is read on resolution — the spell itself is
// on the stack by then, so it never counts against its own condition.
//
// The draw rides Surveil's Then, never the next statement: surveil
// only queues the prompt, and a draw written after it would take the
// cards the player is still deciding about.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "a9471b33-b5b0-408a-9900-6964e5fe42da",
		Name:           "Plan the Heist",
		Purpose:        game.Purpose{Draws: 3, Answers: game.AnswerValue}, // #7971
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.Plot("{3}{U}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			c := ctx.Controller()
			if p := ctx.Game.PlayerByIDForEffect(c); p != nil && (p.Hand == nil || len(p.Hand.Cards) == 0) {
				return effects.Surveil{Player: c, N: 3, ThenTail: ctx.TailN(effects.ThenDrawCards, 3)}.Apply(ctx)
			}
			return ctx.Game.DrawNForEffect(c, 3)
		},
	})
}
