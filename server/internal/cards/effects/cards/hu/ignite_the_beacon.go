package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ignite the Beacon — Instant {4}{W} (War of the Spark, #5520):
//
//	"Search your library for up to two planeswalker cards, reveal them, put
//	 them into your hand, then shuffle."
//
// A library search for a stated quality may find fewer, or none (CR
// 701.23b); the found cards are revealed (CR 701.20a) and the library is
// shuffled afterwards.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1f74d046-e695-4ad9-a27c-8ff1f30d4c23",
		Name:         "Ignite the Beacon",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 2, Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.SearchLibrary{
				Player:    ctx.Controller(),
				Predicate: func(c game.Card) bool { return c.IsPlaneswalker() },
				Dest:      game.ZoneHand,
				Limit:     2,
				Reveal:    true,
				Shuffle:   true,
				Reason:    "Ignite the Beacon — choose up to two planeswalker cards to put into your hand",
			}.Apply(ctx)
		},
	})
}
