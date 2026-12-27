package game

import (
	"slices"

	"github.com/google/uuid"
)

// graveyard_order_prompt.go — "then reorder your graveyard as you choose"
// (Fossil Find, #5458). CR 404.2: "Each graveyard is kept in a single
// face-up pile. A player can examine the cards in any graveyard at any
// time but normally can't change their order." An effect that lets them
// asks for the order; ReorderGraveyardForEffect (graveyard_order.go)
// applies it.
//
// The prompt is the scry family's dialog with no away lane, over a
// graveyard instead of a library: the pile rides PendingChoice.ScryCards
// top-first, and the answer is {top_order}, top-first, naming every card
// in the pile exactly once. Unlike look_at_top it is NOT a look: a
// graveyard is public (CR 404.2), so nobody is made a knower and nothing
// is redacted. It is its own kind, outside IsLookAtTopKind, because no
// card in it is in a library.

// PendingChoiceGraveyardOrder is "reorder your graveyard as you choose".
// The chooser is the graveyard's owner. Answered with {top_order} naming
// every card of the graveyard once, top-first.
const PendingChoiceGraveyardOrder PendingChoiceKind = "graveyard_order"

// AskGraveyardOrderForEffect queues the graveyard-order prompt for
// `player`, over their whole graveyard as it is now, topmost first. A
// pile of fewer than two cards has only one order, so nothing is asked.
// Returns the choice's ID, or uuid.Nil when nothing was queued.
//
// Caller must hold g.mu in write mode.
func (g *Game) AskGraveyardOrderForEffect(player, source uuid.UUID, reason string) uuid.UUID {
	p := g.playerByIDLocked(player)
	if p == nil || p.Graveyard == nil || len(p.Graveyard.Cards) < 2 {
		return uuid.Nil
	}
	if reason == "" {
		reason = "Reorder your graveyard as you choose"
	}
	return g.QueueChoiceForEffect(PendingChoice{
		Kind:       PendingChoiceGraveyardOrder,
		Chooser:    player,
		FromPlayer: player,
		Source:     source,
		Reason:     reason,
		Count:      len(p.Graveyard.Cards),
		ScryCards:  topOfPileOrder(cardIDs(p.Graveyard.Cards), len(p.Graveyard.Cards)),
	})
}

// cardIDs is the instance IDs of cards, in order.
func cardIDs(cards []Card) []uuid.UUID {
	out := make([]uuid.UUID, len(cards))
	for i := range cards {
		out[i] = cards[i].InstanceID
	}
	return out
}

// ResolveGraveyardOrder answers a PendingChoiceGraveyardOrder: `topOrder`
// names every card of the prompt once, top-first. An answer that omits a
// card still in the graveyard, repeats one or names one the prompt did not
// list is refused before the prompt is consumed, so the chooser can try
// again.
//
// No card changes zone, so nothing triggers and no object becomes a new
// one (CR 400.7 is about zone changes).
//
// Caller must NOT hold g.mu.
func (g *Game) ResolveGraveyardOrder(choiceID, chooserID uuid.UUID, topOrder []uuid.UUID) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	idx, choice := g.findChoiceLocked(choiceID)
	if idx < 0 {
		return ErrPendingChoiceNotFound
	}
	if choice.Kind != PendingChoiceGraveyardOrder {
		return ErrInvalidParam
	}
	if choice.Chooser != chooserID {
		return ErrNotTheChooser
	}
	p := g.playerByIDLocked(chooserID)
	if p == nil || p.Graveyard == nil {
		return ErrPlayerNotFound
	}
	_, ordered, err := partitionChoiceCards(choice.ScryCards, g.LiveLookedAtCardsLocked(choice), nil, topOrder)
	if err != nil {
		return err
	}
	// #8910: a card put into the graveyard by hand while the prompt was
	// open was not in it. It stays above the pile, where it landed.
	pile := topOfPileOrder(cardIDs(p.Graveyard.Cards), len(p.Graveyard.Cards))
	order := slices.DeleteFunc(pile, func(id uuid.UUID) bool { return slices.Contains(choice.ScryCards, id) })
	order = append(order, ordered...)
	if err := g.ReorderGraveyardForEffect(chooserID, order); err != nil {
		return err
	}
	g.dequeueChoiceLocked(idx)
	return nil
}
