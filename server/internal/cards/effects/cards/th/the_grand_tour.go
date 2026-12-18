package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Grand Tour — Instant {1}{U} (Mystery Booster Playtest Cards 2021, S82 GAP8 g057,
// seam S8-33, #6479):
//
//	"Exile target permanent, then put it into its owner's hand. That player
//	 discards that card, then puts it on top of their library. Then they put
//	 it onto the battlefield."
//
// The five-zone chain is five keyed steps (route verbs that already carry
// their continuation as data), each told the cards that really reached the
// zone it asked for and handing that card to the next: exile, the owner's
// hand, a discard (madness and "whenever a player discards" see it), the top
// of the owner's library, and the battlefield under the owner's control. A
// step whose card did not arrive where it asked (a commander its owner sent
// to the command zone, CR 903.9b; a replacement that sent the card
// elsewhere) ends the tour there: the card is a new object somewhere else
// (CR 400.7), and nothing later can find it. An illegal target does nothing
// (CR 608.2b). Every step pauses and resumes through its own keyed tail, so a
// prompt in the middle is a restore point.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eddfcf9f-7696-46fb-8589-d8444b438db4",
		Name:         "The Grand Tour",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{RemovesByExile: true, Answers: game.AnswerSurvive | game.AnswerRemove},
		Targets:      effects.TargetPermanent("target permanent"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return ctx.Game.ExileCardKeyedForEffect(id, ctx.Tail(grandTourExiled))
		},
	})
}

// grandTourOne is the single card a step's route landed, if it did.
func grandTourOne(o game.TailOutcome) (uuid.UUID, bool) {
	if len(o.IDs) != 1 {
		return uuid.Nil, false
	}
	return o.IDs[0], true
}

// The tour's steps. Keyed: on-disk identities, never renamed or reused.
var (
	// "then put it into its owner's hand".
	grandTourExiled = effects.CardTail("then/s82-gap8-g057-grand-tour-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
		id, ok := grandTourOne(o)
		if !ok {
			return nil
		}
		return ctx.Game.BounceCardsToHandKeyedForEffect([]uuid.UUID{id}, ctx.Tail(grandTourInHand))
	})
	// "That player discards that card".
	grandTourInHand = effects.CardTail("then/s82-gap8-g057-grand-tour-in-hand", func(ctx *effects.Context, o game.TailOutcome) error {
		id, ok := grandTourOne(o)
		if !ok {
			return nil
		}
		card, found := ctx.Game.LookupCardForEffect(id)
		if !found {
			return nil
		}
		return ctx.Game.DiscardCardsKeyedForEffect(card.Owner, []uuid.UUID{id}, ctx.Source(), ctx.Tail(grandTourDiscarded))
	})
	// "then puts it on top of their library".
	grandTourDiscarded = effects.CardTail("then/s82-gap8-g057-grand-tour-discarded", func(ctx *effects.Context, o game.TailOutcome) error {
		id, ok := grandTourOne(o)
		if !ok {
			return nil
		}
		return ctx.Game.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{id}, game.TuckOptions{}, ctx.Tail(grandTourOnTop))
	})
	// "Then they put it onto the battlefield."
	grandTourOnTop = effects.CardTail("then/s82-gap8-g057-grand-tour-on-top", func(ctx *effects.Context, o game.TailOutcome) error {
		id, ok := grandTourOne(o)
		if !ok {
			return nil
		}
		card, found := ctx.Game.LookupCardForEffect(id)
		if !found {
			return nil
		}
		return ctx.Game.PutCardsFromLibraryOntoBattlefieldKeyedForEffect([]uuid.UUID{id}, game.LibraryEntryOptions{Controller: card.Owner}, game.KeyedTail{})
	})
)
