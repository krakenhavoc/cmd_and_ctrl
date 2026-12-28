package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_to_hand.go — the continuation shared by every "choose a
// card in a graveyard; it goes to its owner's hand" clause.
//
// Its own file rather than a tail on helpers.go, per the convention
// enters_tapped.go set: concurrent card batches collide on shared
// files.

// returnPickedToHand is the keyed continuation (ChooseCardsPrompt.ThenKey)
// of a pick over a graveyard whose answer goes to its owner's hand —
// Skullwinder's opponent's mandatory half, Ripples of Undeath's "put a
// card from among those cards into your hand", Takenuma's channel. The
// prompt carries the asking item (ChooseCardsPrompt.Asked), so the body
// runs against a Context rebuilt from it and a table waiting on the pick
// is a restore point (#4253). An on-disk key: never renamed, never reused.
//
// An empty pick is a legal answer to any prompt with a floor of zero
// and moves nothing.
var returnPickedToHand = AskedPick("choose-cards/return-picked-to-hand", func(ctx *Context, r game.CardsChosen) error {
	return PutMilledIntoHand(ctx, r.Picked)
})

// queueReturnPickedToHand asks `chooser` for one of
// `cards`, which sit in a graveyard (or, milled, in exile), and returns the
// picked card to its owner's hand: returnPickedToHand, with the zone re-checked
// on submit, since a card can leave it between the question and the answer.
func QueueReturnPickedToHand(ctx *Context, chooser uuid.UUID, question string, cards []uuid.UUID) {
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    chooser,
		FromPlayer: chooser,
		Source:     ctx.Source(),
		Question:   question,
		Cards:      cards,
		Min:        1,
		Max:        1,
		LiveZone:   MilledPickZone(ctx.Game, cards),
		ThenKey:    returnPickedToHand,
		Asked:      game.NewAskedItem(ctx.Item),
	})
}

// ReturnToHandThen returns the ids still in a graveyard to their owners'
// hands, then runs `then`, told the cards that reached a hand (TailOutcome.IDs).
// For an effect that goes on to read what was returned: a commander's owner
// may choose the command zone instead (CR 903.9b), and the tail waits for the
// answer. It runs once on every outcome, with nothing to return too.
func ReturnToHandThen(g *game.Game, ids []uuid.UUID, then game.KeyedTail) error {
	return g.BounceCardsToHandKeyedForEffect(StillInAGraveyard(g, ids), then)
}

// ReturnToHandThenDraw returns the card, then its controller draws n cards
// once it has moved ("If it's a Zombie card, draw a card").
func ReturnToHandThenDraw(ctx *Context, id uuid.UUID, n int) error {
	return ReturnToHandThen(ctx.Game, []uuid.UUID{id}, ctx.TailN(ThenDrawCards, n))
}

// ReturnPickedToHandNow returns each picked graveyard card to its owner's
// hand, for a body that already holds the answer (Echoing Return).
func ReturnPickedToHandNow(ctx *Context, picked []uuid.UUID) error {
	for _, id := range picked {
		if err := (ReturnFromGraveyard{Target: id, Dest: game.ZoneHand}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
