package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Conundrum of Bowls — Enchantment — Saga {2}{U}{U} (Alchemy: Wilds of
// Eldraine, S82 GAP7 batch f112, #6479):
//
//	"I — Seek a card with mana value less than the number of cards in your
//	 hand.
//	 II — Seek a card with mana value greater than the number of cards in
//	 your hand.
//	 III — Count the number of cards in your hand. You may cast a spell with
//	 mana value equal to that number from your hand without paying its mana
//	 cost."
//
// The hand is counted as each chapter resolves (the sought card is not yet
// in it). Chapter III counts once and offers the free cast of a spell of
// exactly that mana value, a land never being a spell (CR 305.9).
//
// No simplification.
func init() {
	const name = "The Conundrum of Bowls"
	effects.Register(effects.Spec{
		OracleID:     "13aa8233-fbfe-4632-86c8-8185553e304e",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 2},
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, effects.SagaChapterLabel(name, 1, "seek a card with mana value less than the number of cards in your hand"),
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					n := effects.CardsInHand(g, ctx.Controller())
					return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.ManaValue() < n }}.Apply(ctx)
				}),
			effects.ChapterTrigger(2, effects.SagaChapterLabel(name, 2, "seek a card with mana value greater than the number of cards in your hand"),
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					n := effects.CardsInHand(g, ctx.Controller())
					return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.ManaValue() > n }}.Apply(ctx)
				}),
			effects.ChapterTrigger(3, effects.SagaChapterLabel(name, 3, "you may cast a spell with mana value equal to the cards in your hand without paying its mana cost"),
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					n := effects.CardsInHand(g, ctx.Controller())
					effects.OfferFreeHandCast(ctx, ctx.Controller(), conundrumFreeCast, "a spell with that mana value",
						effects.AnySpell.WithManaValueAtLeast(n).WithManaValueAtMost(n))
					return nil
				}),
		},
	})
}

var conundrumFreeCast = effects.RegisterFreeHandCastOffer("choose-cards/the-conundrum-of-bowls-cast", "The Conundrum of Bowls")
