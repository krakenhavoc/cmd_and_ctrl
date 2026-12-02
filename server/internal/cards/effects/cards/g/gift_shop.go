package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gift Shop — Artifact — Attraction (Unfinity, S82 #6479):
//
//	"Visit — Choose one that hasn't been chosen.
//	 • Create a 1/1 red Balloon creature token with flying.
//	 • Create a 2/2 pink Teddy Bear creature token.
//	 • Create two Food tokens.
//	 • You get {TK}{TK}{TK}.
//	 • You may put a sticker on a nonland permanent you own."
//
// ChooseOneNotChosen (ADR 0097; Sol'Kanar's shape): each bullet once for this
// Attraction, the memory ending with the object (CR 400.7), and a visit with
// none left is removed (CR 700.2b). The Teddy Bear is "pink", which is no
// Magic colour, so the token has none (the printed token card has none); the
// ticket counters and the sticker are ADR 0208's.
//
// No simplification.
func init() {
	const name = "Gift Shop"
	visit := effects.Visit(name, func(*game.Game, *game.StackItem) error { return nil })
	visit.Modes = effects.ChooseOneNotChosen(
		effects.ModeDoing("Create a 1/1 red Balloon creature token with flying.", nil, func(item *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("1/1 red Balloon creature with flying"), N: 1}.Apply(ctx)
		}),
		effects.ModeDoing("Create a 2/2 pink Teddy Bear creature token.", nil, func(item *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("2/2 pink Teddy Bear"), N: 1}.Apply(ctx)
		}),
		effects.ModeDoing("Create two Food tokens.", nil, func(item *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.CreateToken{Controller: item.Controller, Template: effects.FoodToken(), N: 2}.Apply(ctx)
		}),
		effects.ModeDoing("You get {TK}{TK}{TK}.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.GetTickets{N: 3}.Apply(ctx)
		}),
		effects.ModeDoing("You may put a sticker on a nonland permanent you own.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.PutASticker{}.Apply(ctx)
		}),
	)
	effects.Register(effects.Spec{
		OracleID:     "dd640def-3643-4fba-98f4-6b2815e96b10",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{visit},
	})
}
