package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reckless Handling — Sorcery {1}{R} (EDHREC rank 2705):
//
//	"Search your library for an artifact card, reveal it, put it into
//	 your hand, shuffle, then discard a card at random. If an artifact
//	 card was discarded this way, Reckless Handling deals 2 damage to
//	 each opponent."
//
// Gamble for artifacts, with a consolation prize when the random
// discard eats the tutor target. The search is the S22 chooser
// (reveal, to hand, shuffle), and everything after "then" is chained
// in the search's continuation — the random discard has to see the
// tutored card in hand, which is the joke the card is built on. The
// discarded card is read back off the discard event the random
// discard just logged (b25DiscardedByAfter, bounded to events after
// the search so an older discard is never mistaken for this one),
// and an artifact — the tutored card or any other artifact in hand —
// deals 2 to each opponent. An empty hand discards nothing and deals
// nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f1ea7dc5-01cb-4780-947c-08ea9324c52f",
		Name:         "Reckless Handling",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Tutors: 1, Discards: 1},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			controller := item.Controller
			return effects.SearchLibrary{
				Player:    controller,
				Predicate: func(c game.Card) bool { return c.IsArtifact() },
				Dest:      game.ZoneHand,
				Limit:     1,
				Reveal:    true,
				Shuffle:   true,
				Reason:    "Reckless Handling — search your library for an artifact card",
				ThenTail:  ctx.ItemTail(recklessHandlingDiscard),
			}.Apply(ctx)
		},
	})
}

// recklessHandlingDiscard is "then discard a card at random. If an artifact
// card is discarded this way, this spell deals 2 damage to each opponent". An
// on-disk key.
var recklessHandlingDiscard = effects.CardTail("reckless-handling/discard-at-random", func(ctx *effects.Context, o game.TailOutcome) error {
	g, controller := ctx.Game, o.Tail.Player
	mark := effects.B25LastEventSeq(g)
	if err := g.DiscardRandomForEffect(controller, 1); err != nil {
		return err
	}
	discarded, ok := effects.B25DiscardedByAfter(g, controller, mark)
	if !ok || !discarded.IsArtifact() {
		return nil
	}
	return effects.DamageToEachOpponent(g, ctx.Item, 2)
})
