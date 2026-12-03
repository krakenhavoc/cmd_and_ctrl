package game

import "github.com/google/uuid"

// opening_hand_exile.go — the exile shape of CR 103.6 (S82 gap7 f171,
// #6479): "If this card is in your opening hand, you may exile it. If you
// do, create four Time Walk token cards and shuffle them into your deck."
// (Time Sidewalk).
//
// It is asked at the same moment and in the same order as the entry and
// reveal shapes (offerOpeningHandActionsLocked), as a private keyed
// confirm. A yes exiles the card from its owner's hand (a public move, so
// the table sees which card it was) and, if it was exiled, runs the
// action's registered tail with the exiled card, controlled by that
// player. A no leaves the card in hand.

// OpeningHandExile is what an exiled opening-hand card does. Plain data:
// the rest of the sentence is a registered tail, so the catalog entry
// gains no closure route and a table waiting on the question is a restore
// point.
type OpeningHandExile struct {
	// Then is "if you do, …": run with the exiled card's ID once it is in
	// exile, its Player the card's owner and its Source the card.
	Then TailRef
}

func openingHandExileQuestion(name string) string {
	return "Exile " + name + " from your opening hand?"
}

// queueOpeningHandExileOfferLocked queues one card's exile Confirm, private
// to its chooser for the reason the entry offer's is.
//
// Caller must hold g.mu.
func (g *Game) queueOpeningHandExileOfferLocked(seat, cardID uuid.UUID, name string) {
	id, err := g.QueueConfirmKeyedForEffect(ConfirmPrompt{
		Chooser:      seat,
		Source:       cardID,
		Question:     openingHandExileQuestion(name),
		AcceptLabel:  "Exile it",
		DeclineLabel: "Keep it in my hand",
	}, openingHandExileAnswer, nil)
	if err != nil {
		return
	}
	if _, c := g.findChoiceLocked(id); c != nil {
		c.private = true
	}
}

// openingHandExileAnswer is the answer to an exile offer. An on-disk key:
// never renamed, never reused. The card is the prompt's source and must
// still be in the chooser's hand; its action is read from the catalog
// again, as the other answers read it.
var openingHandExileAnswer = RegisterConfirmThen("confirm/opening-hand-exile", func(g *Game, r ConfirmAnswer) error {
	if !r.Accepted || CatalogOpeningHand == nil {
		return nil
	}
	p := g.playerByIDLocked(r.Chooser)
	if p == nil || p.Hand == nil {
		return nil
	}
	c, ok := g.cardInZoneLocked(p.Hand, r.Source)
	if !ok {
		return nil
	}
	act := CatalogOpeningHand(catalogKeyOf(&c))
	if act == nil || act.Exile == nil {
		return nil
	}
	return g.ExileCardKeyedForEffect(r.Source, KeyedTail{Ref: act.Exile.Then, Player: r.Chooser, Source: r.Source})
})
