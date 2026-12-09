package game

import (
	"fmt"

	"github.com/google/uuid"
)

// opening_hand.go — CR 103.6: actions a card in an opening hand lets
// its owner take before the game begins (ADR 0133). The one shape the
// catalog has is "you may begin the game with this on the battlefield"
// (CR 103.6a): the Leylines, Leyline Axe, and Gemstone Caverns with its
// two riders. "You may reveal this card from your opening hand" is a
// different shape (a reveal that arms a delayed trigger), and lives in
// opening_hand_reveal.go (#6101).
//
// # When
//
// The mulligan window closes when every live seat has kept
// (settleMulliganLocked). That is the moment CR 103.6 describes — the
// starting hands are final — so it is where each seat is asked, in turn
// order from the starting player (CR 103.6), once per qualifying card
// in hand order.
//
// The questions are queued as ordinary Confirm prompts together, not one
// after another, and the first step's entry hooks run as they always
// did. That is a deliberate narrowing of "before the game begins" and
// ADR 0133 says what it costs: the table is parked on the prompts the
// way it is on any open choice (ChoiceBlocksTable), so no one acts
// before they are answered, and nothing in the catalog can see the
// difference — the untap and upkeep entry of turn one have no
// permanents to act on yet, and a permanent that arrives afterwards
// enters untapped like any other. What the choice does buy is that no
// answer can be left dangling by a seat that departs mid-prompt: the
// continuation is the prompt's own branch, and a dropped prompt simply
// leaves the card in hand.
//
// # What it never does
//
// It never runs for a card whose spec declares no OpeningHandAction, so
// a game with none in any opening hand queues nothing and behaves
// exactly as before. It is never offered twice: the window closes once.

// OpeningHandAction is a CR 103.6 action a card offers from its owner's
// opening hand (Spec.OpeningHand): "you may begin the game with this on
// the battlefield". The zero value is the plain Leyline clause.
//
// Plain data on purpose: the three riders printed on real cards are
// fields rather than closures, so the catalog entry is restorable and
// the ADR 0041 closure ratchet gains no route. A card that prints a
// fourth rider adds a fourth field here.
type OpeningHandAction struct {
	// NotStartingPlayer is Gemstone Caverns' "and you're not the
	// starting player" (Game.StartingSeat): the action is not offered
	// to the seat that takes the first turn.
	NotStartingPlayer bool

	// EntersWithCounters are counters the card has as the game begins —
	// Gemstone Caverns' "with a luck counter on it". Put on after the
	// card has entered rather than as it enters: nothing can respond to
	// an opening-hand action, so the two are indistinguishable, and a
	// counter on a permanent that is already there cannot be doubled by
	// a replacement that is not there yet.
	EntersWithCounters map[string]int

	// ExileFromHand is "if you do, exile a card from your hand": how
	// many cards its owner then exiles from what is left in their
	// hand, chosen by them. Zero is every Leyline. A hand with fewer
	// cards exiles what it has (CR 701.17b-style: do as much as you
	// can).
	ExileFromHand int

	// Reveal is the other CR 103.6 shape: "You may reveal this card
	// from your opening hand. If you do, at the beginning of your first
	// upkeep, …" (Devourer of Destiny, #6101). When it is set the
	// action is a reveal and not an entry: the card stays in its
	// owner's hand and the three riders above are not read
	// (opening_hand_reveal.go).
	Reveal *OpeningHandReveal

	// Exile is the third CR 103.6 shape: "If this card is in your opening
	// hand, you may exile it. If you do, …" (Time Sidewalk, S82 gap7 f171,
	// opening_hand_exile.go). When it is set the action is an exile and
	// not an entry, and the riders above are not read.
	Exile *OpeningHandExile

	// BecomeStartingPlayer is the fourth shape: "If <this> is in your
	// opening hand and you're not the starting player, you may reveal it.
	// If you do, you become the starting player." (Impatient Iguana, S82
	// seam S10-20, starting_player_reveal.go). Set with NotStartingPlayer.
	// When it is set the action is this reveal and not an entry.
	BecomeStartingPlayer bool
}

// CatalogOpeningHand returns a card's opening-hand action, or nil when
// it offers none. Installed at init to read CardDef.OpeningHand; a
// game-package test can replace it without importing the catalog.
var CatalogOpeningHand func(key string) *OpeningHandAction

// offerOpeningHandActionsLocked asks every seat, in turn order from the
// starting seat (CR 103.6), whether to take each opening-hand action
// its hand offers. Called once, from the close of the mulligan window,
// after every hand is final.
//
// Caller must hold g.mu.
func (g *Game) offerOpeningHandActionsLocked() (holdFirstStep bool) {
	if CatalogOpeningHand == nil {
		return false
	}
	n := len(g.Seats)
	var starter *startingPlayerOffer
	for k := 0; k < n; k++ {
		seat := g.Seats[(g.StartingSeat+k)%n]
		if seat == nil || seat.Eliminated || seat.Hand == nil {
			continue
		}
		// Read the hand before queueing anything: the prompts hold the
		// card's identity, not a position in a slice that a later answer
		// reshapes.
		type offer struct {
			id     uuid.UUID
			name   string
			action *OpeningHandAction
		}
		var offers []offer
		for i := range seat.Hand.Cards {
			c := &seat.Hand.Cards[i]
			act := CatalogOpeningHand(catalogKeyOf(c))
			if act == nil || (act.NotStartingPlayer && seat.Seat == g.StartingSeat) {
				continue
			}
			offers = append(offers, offer{id: c.InstanceID, name: c.Name, action: act})
		}
		for _, o := range offers {
			if o.action.BecomeStartingPlayer {
				// S10-20: asked one seat at a time, in turn order, once
				// the others are queued (starting_player_reveal.go).
				if starter == nil {
					starter = &startingPlayerOffer{seat: seat.ID, card: o.id, name: o.name}
				}
				continue
			}
			if o.action.Reveal != nil {
				g.queueOpeningHandRevealOfferLocked(seat.ID, o.id, o.name)
				continue
			}
			if o.action.Exile != nil {
				g.queueOpeningHandExileOfferLocked(seat.ID, o.id, o.name)
				continue
			}
			g.queueOpeningHandOfferLocked(seat.ID, o.id, o.name, o.action)
		}
	}
	if starter != nil {
		g.queueStartingPlayerOfferLocked(*starter, g.Seats[g.StartingSeat].ID)
		return true
	}
	return false
}

// openingHandQuestion is the prompt's header, the card's own words.
func openingHandQuestion(name string, act *OpeningHandAction) string {
	q := fmt.Sprintf("Begin the game with %s on the battlefield?", name)
	if act.ExileFromHand > 0 {
		q += " If you do, you exile a card from your hand."
	}
	return q
}

// queueOpeningHandOfferLocked queues one card's Confirm prompt. The
// answer "yes" runs takeOpeningHandActionLocked; "no" leaves the card in
// hand, to be drawn and cast like any other.
//
// The prompt is private to its chooser (PendingChoice.private): the
// card is in a hidden zone, and naming it on every seat's wire would
// tell the table what is in an opening hand that its owner may yet keep
// there. The table still sees that the seat owes an answer, which it
// has to — the game waits on it.
//
// Caller must hold g.mu.
func (g *Game) queueOpeningHandOfferLocked(seat, cardID uuid.UUID, name string, act *OpeningHandAction) {
	id, err := g.QueueConfirmKeyedForEffect(ConfirmPrompt{
		Chooser:      seat,
		Source:       cardID,
		Question:     openingHandQuestion(name, act),
		AcceptLabel:  "Begin the game with it",
		DeclineLabel: "Keep it in my hand",
	}, openingHandOfferAnswer, nil)
	if err != nil {
		return
	}
	if _, c := g.findChoiceLocked(id); c != nil {
		c.private = true
	}
}

// openingHandOfferAnswer is the answer to an opening-hand offer, a
// registered key (#4298) so a table waiting on the question is a restore
// point. The card is the prompt's source; the action is read from the
// catalog again when the answer arrives, because the prompt carries the
// card's identity and the catalog is the one place its action is declared.
// A decline leaves the card in hand. The card must still be in its
// owner's hand (takeOpeningHandActionLocked).
var openingHandOfferAnswer = RegisterConfirmThen("confirm/opening-hand-offer", func(g *Game, r ConfirmAnswer) error {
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
	if act == nil {
		return nil
	}
	return g.takeOpeningHandActionLocked(r.Chooser, r.Source)
})

// takeOpeningHandActionLocked puts the card onto the battlefield from
// its owner's hand and does what the rest of the sentence says. The card
// must still be in that hand: a prompt answered after the hand changed
// (a departed seat's, a rider that exiled it) does nothing rather than
// conjure a card.
//
// The entry is the ordinary keyed hand door (PutFromHandOntoBattlefieldKeyed
// ForEffect), so the CR 614 window, the layer timestamp and the card's
// own enters hooks are the same as any other arrival, and a card that is
// not a permanent card is refused there (CR 110.4) rather than here.
//
// Caller must hold g.mu.
func (g *Game) takeOpeningHandActionLocked(seat, cardID uuid.UUID) error {
	p := g.playerByIDLocked(seat)
	if p == nil || p.Hand == nil || !p.Hand.Contains(cardID) {
		return nil
	}
	return g.PutFromHandOntoBattlefieldKeyedForEffect(cardID, HandEntryOptions{},
		KeyedTail{Ref: openingHandEnteredRef, Player: seat, Source: cardID})
}

// openingHandEnteredRef is the rest of an opening-hand action as a
// registered tail (#4253 slice 6): the counters it enters with and the
// card its owner then exiles from their hand. The action is read from the
// catalog again by the entered card's key (the prompt carries the card's
// identity, and the catalog is the one place its action is declared), the
// seat and the card are the tail's Player and Source. An on-disk key: never
// renamed, never reused.
var openingHandEnteredRef = RegisterTail("engine/opening-hand-entered", func(g *Game, o TailOutcome) error {
	if len(o.IDs) == 0 || CatalogOpeningHand == nil {
		return nil
	}
	entered, seat := o.IDs[0], o.Tail.Player
	c := findBattlefieldCard(g, entered)
	if c == nil {
		return nil
	}
	act := CatalogOpeningHand(catalogKeyOf(c))
	if act == nil {
		return nil
	}
	for name, n := range act.EntersWithCounters {
		// #3942: the player taking the opening-hand action.
		if err := g.AddCounterByForEffect(seat, entered, name, n); err != nil {
			return err
		}
	}
	return g.queueOpeningHandExileLocked(seat, entered, act.ExileFromHand)
})

// queueOpeningHandExileLocked is "exile a card from your hand": its
// owner picks `n` of what is left in their hand, and those cards go to
// exile. Nothing is asked of an empty hand, and a hand of exactly `n`
// still asks (the prompt does not short-circuit a forced pick, for the
// reason QueueChooseCardsForEffect gives).
//
// Caller must hold g.mu.
func (g *Game) queueOpeningHandExileLocked(seat, source uuid.UUID, n int) error {
	if n <= 0 {
		return nil
	}
	p := g.playerByIDLocked(seat)
	if p == nil || p.Hand == nil || len(p.Hand.Cards) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(p.Hand.Cards))
	for i := range p.Hand.Cards {
		ids = append(ids, p.Hand.Cards[i].InstanceID)
	}
	if n > len(ids) {
		n = len(ids)
	}
	g.QueueChooseCardsForEffect(ChooseCardsPrompt{
		Chooser:  seat,
		Source:   source,
		Question: "Exile a card from your hand",
		Cards:    ids,
		Min:      n,
		Max:      n,
		LiveZone: ZoneHand,
		// #4361 S7a: a registered continuation, so a table waiting on
		// the exile is a restore point.
		ThenKey: openingHandExileThen,
	})
	return nil
}

// openingHandExileThen exiles the cards picked from the hand. An on-disk
// key: never renamed, never reused.
var openingHandExileThen = RegisterChooseCardsThen("choose-cards/opening-hand-exile", func(g *Game, r CardsChosen) error {
	for _, id := range r.Picked {
		if err := g.ExileCardForEffect(id); err != nil {
			return err
		}
	}
	return nil
})
