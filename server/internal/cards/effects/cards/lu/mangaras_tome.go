package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mangara's Tome — Artifact — Book {5} (Mirage, #5633):
//
//	"When this artifact enters, search your library for five cards, exile
//	 them in a face-down pile, and shuffle that pile. Then shuffle your
//	 library.
//	 {2}: The next time you would draw a card this turn, instead put the
//	 top card of the exiled pile into its owner's hand."
//
// The enters ability searches for five cards (fewer only if the library
// holds fewer, CR 701.23d) and exiles them face down, where nobody may
// look at them (CR 406.3), LINKED to this object (CR 607.2a). The pile's
// order is the linked cards' order in exile, top last; it is shuffled
// (CR 701.24a, game.ShuffleExiledWithForEffect) and then the library is.
//
// The activated ability is a one-shot draw replacement for this turn (the
// S82 seam, game/next_draw_linked_pile.go): the next time its controller
// would draw a card, that draw is replaced (CR 614.6) by putting the top
// card of the pile into its owner's hand, which is not a draw. Activated
// twice, it replaces two draws. A pile with nothing left replaces the
// draw with nothing. The pile is this object's: a Tome that left the
// battlefield and returned is a new object with no pile (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f515c691-07be-47ea-8bc0-46221eab8b46",
		Name:         "Mangara's Tome",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Mangara's Tome — search your library for five cards and exile them in a face-down pile",
				mangarasTomeEnters),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: The next time you would draw a card this turn, instead put the top card of the exiled pile into its owner's hand.",
			Cost:    effects.ManaCost("{2}"),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ref, ok := g.SourceObjectForEffect(item)
				if !ok {
					return nil
				}
				g.NextDrawFromLinkedPileForEffect(item.SourceCardID, item.Controller, ref,
					"Mangara's Tome — your next draw this turn is the top card of the exiled pile")
				return nil
			},
		}},
	})
}

// mangarasTomeEnters is the search and the face-down linked exile.
func mangarasTomeEnters(g *game.Game, item *game.StackItem) error {
	ref, ok := g.SourceObjectForEffect(item)
	if !ok {
		return nil
	}
	ctx := effects.NewContext(g, item)
	return effects.SearchLibrary{
		Player:   item.Controller,
		Dest:     game.ZoneExile,
		Limit:    5,
		FaceDown: game.FaceDownExiled,
		LinkTo:   game.PermissionCardRef(ref),
		Shuffle:  true,
		Source:   item.SourceCardID,
		Reason:   "Mangara's Tome — five cards to exile in a face-down pile",
		ThenTail: ctx.ItemTail(mangarasTomeShufflePile),
	}.Apply(ctx)
}

// mangarasTomeShufflePile shuffles the exiled pile. An on-disk key.
var mangarasTomeShufflePile = effects.CardTail("mangaras-tome/shuffle-pile", func(ctx *effects.Context, _ game.TailOutcome) error {
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	ctx.Game.ShuffleExiledWithForEffect(game.PermissionCardRef(ref), ctx.Controller())
	// #6175: the exiled cards are a face-down pile.
	effects.NotePileOrGuess(ctx)
	return nil
})
