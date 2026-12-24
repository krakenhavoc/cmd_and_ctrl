package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Contract from Below — Sorcery {B} (Limited Edition Alpha, S82 OLD batch 902,
// #5642):
//
//	"Remove this card from your deck before playing if you're not playing for
//	 ante.
//	 Discard your hand, ante the top card of your library, then draw seven
//	 cards."
//
// An ante card, built with its ante text inert (docs/adding-cards.md, "Ante
// cards", #5724, CR 407): C2 has no ante zone, so "ante the top card" does
// nothing and the rest still happens (CR 609.3), which is "discard your hand,
// then draw seven cards". The deck-building sentence is not an ability. The
// discard is the whole hand, so there is no choice (Change of Fortune's
// instruction), and the draw waits for any prompt the discard asks.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9e0ed4b0-28b5-44be-ab83-f1e8eb07138d",
		Name:         "Contract from Below",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{DiscardsHand: true},
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				_, err := effects.DiscardWholeHand(ctx.Game, ctx.Controller())
				return err
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.DrawCards{Player: ctx.Controller(), N: 7}.Apply(ctx)
			}),
		),
	})
}
