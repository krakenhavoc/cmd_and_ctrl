package game

import (
	"errors"

	"github.com/google/uuid"
)

// mulligan_look_top.go — No-Regrets Egret's clause (S9-13, #6479): "Any
// time you could mulligan and No-Regrets Egret is in your hand, you may
// reveal No-Regrets Egret. If you do, look at the top two cards of your
// library. (Put those cards back in the same order. You can still
// mulligan.)"
//
// # The shape
//
// Serum Powder's (mulligan_exile_hand.go), with a look in place of the
// exile: a further answer in the opening-hand window, on the wire as
// mulligan_reveal_look. "Any time you could mulligan" is read exactly as
// for the Powder (MulliganExileHandOfferLocked's gates): the seat whose
// decision it is, while a mulligan is still on offer to it, the card in
// that seat's hand.
//
// The card is revealed to the table (CR 701.20a, RevealForEffect: every
// seat becomes a knower of it in the hand, and the reveal is announced),
// and the seat looks at the top N cards of its library (CR 701.20b: it
// alone becomes a knower of them, LookAtTopOfPlayersLibraryForEffect).
// Nothing moves, so "put those cards back in the same order" needs no
// step, and nothing about the mulligan changes: the seat has not
// answered, and decides again.
//
// The offer is withdrawn while the seat already knows every card the
// look would show (each top card already has it as a knower): taking it
// again would show nothing new, and a bot or a client repeating it would
// never leave the window. A mulligan shuffles the library and clears
// what the seat knew of it, so the offer comes back on the new hand.
//
// Plain data on the catalog row (CardDef.MulliganRevealLookTop, read
// through catalogDef) and no new state on Game or Player: the knowledge
// rides on the cards (Card.knowers), so a restore point needs nothing
// new (#522).

// ErrNoMulliganLookCard is returned by MulliganRevealLook when the named
// card is not in the seat's hand, does not have the clause, or the look
// would show nothing new.
var ErrNoMulliganLookCard = errors.New("game: that card is not in your hand, or there is nothing new to look at")

// mulliganLookTopN is how many cards `c`'s catalog row lets its owner
// look at by revealing it during the mulligan; 0 when none.
func mulliganLookTopN(c *Card) int {
	if d := catalogDef(catalogKeyOf(c)); d != nil {
		return d.MulliganRevealLookTop
	}
	return 0
}

// mulliganLookShowsSomethingLocked reports whether looking at the top n
// cards of p's library would show p a card it does not already know.
func mulliganLookShowsSomethingLocked(p *Player, n int) bool {
	if p.Library == nil || n <= 0 {
		return false
	}
	size := p.Library.Size()
	for i := 0; i < n && i < size; i++ {
		if !p.Library.Cards[size-1-i].IsKnownTo(p.ID) {
			return true
		}
	}
	return false
}

// mulliganLookCardLocked returns the first card in p's hand with the
// clause whose look would show something new, or uuid.Nil. Caller must
// hold g.mu.
func mulliganLookCardLocked(p *Player) uuid.UUID {
	if p == nil || p.Hand == nil {
		return uuid.Nil
	}
	for i := range p.Hand.Cards {
		c := &p.Hand.Cards[i]
		if n := mulliganLookTopN(c); n > 0 && mulliganLookShowsSomethingLocked(p, n) {
			return c.InstanceID
		}
	}
	return uuid.Nil
}

// MulliganRevealLookOfferLocked returns the card the seat may reveal to
// look at the top of its library right now, or uuid.Nil: the gates
// MulliganRevealLook checks, for the legal-move enumerator (#544).
// Caller must hold g.mu (read is enough).
func (g *Game) MulliganRevealLookOfferLocked(p *Player) uuid.UUID {
	if p == nil || g.State != StateActive || !g.MulligansOpen || g.OpeningRoll != nil ||
		g.PendingDealSeat != nil || g.BackupHandsOpenLocked() {
		return uuid.Nil
	}
	if p.Eliminated || p.HandKept || g.MulliganDeciderLocked() != p.Seat || !g.MulliganAllowedLocked(p) {
		return uuid.Nil
	}
	return mulliganLookCardLocked(p)
}

// MulliganRevealLook is No-Regrets Egret's clause, taken by playerID
// with the card cardID from its hand: reveal it, then look at the top N
// cards of the library. Refused out of turn and outside the window like
// Mulligan, and when cardID is not a card in the hand with the clause.
func (g *Game) MulliganRevealLook(playerID, cardID uuid.UUID) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	if g.OpeningRoll != nil {
		return ErrOpeningRollOpen
	}
	if g.PendingDealSeat != nil || g.BackupHandsOpenLocked() {
		return ErrDealPending
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	if p.Eliminated {
		return ErrPlayerEliminated
	}
	if !g.MulligansOpen || p.HandKept {
		return ErrMulligansClosed
	}
	if g.MulliganDeciderLocked() != p.Seat {
		return ErrNotYourMulligan
	}
	if !g.MulliganAllowedLocked(p) {
		return ErrNoMoreMulligans
	}
	var card *Card
	for i := range p.Hand.Cards {
		if p.Hand.Cards[i].InstanceID == cardID {
			card = &p.Hand.Cards[i]
			break
		}
	}
	if card == nil {
		return ErrNoMulliganLookCard
	}
	n := mulliganLookTopN(card)
	if n <= 0 || !mulliganLookShowsSomethingLocked(p, n) {
		return ErrNoMulliganLookCard
	}
	name := card.Name
	g.RevealForEffect(RevealSpec{
		Player: p.ID,
		Source: cardID,
		Cards:  []uuid.UUID{cardID},
		Reason: name + " — reveal it, then look at the top of your library",
	})
	g.LookAtTopOfPlayersLibraryForEffect(p.ID, p.ID, n)
	return nil
}
