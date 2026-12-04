package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Urza's Hot Tub — Artifact {2} (Unhinged, #6479 f163):
//
//	"{2}, Discard a card: Search your library for a card that shares a
//	 complete word in its name with the discarded card, reveal it, put it
//	 into your hand, then shuffle."
//
// The discard is a cost (CR 118.3), so the name is read from the payment
// record (Context.DiscardedCard, CR 400.7j) wherever the discard put the
// card. A complete word is a run of letters and digits between spaces, with
// the punctuation at its ends set aside and case ignored, so "Urza's" is the
// word "urza's" and "Hot Tub" shares nothing with "Hot-Tub"; a word is
// never matched as part of a longer one. The search names a quality, so it
// may find nothing (CR 701.23b); the library is shuffled either way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c940ca6e-bb9a-46d7-a7dd-1de15debb916",
		Name:         "Urza's Hot Tub",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Discard a card: Search your library for a card that shares a complete word in its name with the discarded card, reveal it, put it into your hand, then shuffle.",
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.DiscardACard()),
			Purpose: game.Purpose{Answers: game.AnswerValue, Tutors: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				discarded, ok := ctx.DiscardedCard()
				if !ok {
					return nil
				}
				name := discarded.Name
				return effects.SearchLibrary{
					Player:    item.Controller,
					Predicate: func(c game.Card) bool { return effects.SharesAWordInName(c.Name, name) },
					Dest:      game.ZoneHand,
					Limit:     1,
					Reveal:    true,
					Shuffle:   true,
					Reason:    "Urza's Hot Tub — search for a card that shares a complete word in its name with " + name,
					Source:    item.SourceCardID,
				}.Apply(ctx)
			},
		}},
	})
}
