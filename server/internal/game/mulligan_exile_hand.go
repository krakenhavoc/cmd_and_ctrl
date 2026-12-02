package game

import (
	"errors"

	"github.com/google/uuid"
)

// mulligan_exile_hand.go — Serum Powder's clause (#6126): "Any time you
// could mulligan and this card is in your hand, you may exile all the
// cards from your hand, then draw that many cards. (You can do this in
// addition to taking mulligans.)"
//
// # The shape
//
// A third answer in the opening-hand window, beside KeepHand and
// Mulligan, on the wire as mulligan_exile_hand. "Any time you could
// mulligan" is the seat whose decision it is (CR 103.5: in turn order,
// MulliganDeciderLocked) while a mulligan is still on offer to it
// (MulliganAllowedLocked, the engine's reading of "could mulligan",
// ADR 0168 decision 1). The card must be in that seat's hand.
//
// The whole hand goes to exile, face up (exile is public), the Powder
// with it, and the seat draws as many cards as left the hand, from the
// top of its library and without a shuffle. A library that runs out
// draws what it has, as the window's mulligan does.
//
// It is not a mulligan. MulligansTaken does not move, so neither the
// London mulligan's bottom count (MulliganBottomCountLocked) nor the
// free mulligan changes. The seat has not answered for this round
// either: MulliganDecided stays false and the same seat decides again,
// on its new hand — keep, mulligan, or another Powder if it drew one.
//
// Plain data on the catalog row (CardDef.MulliganExileHand) and no new
// state on Game or Player: the cards it moves are in ordinary zones, so
// a restore point needs nothing new (#522).

// ErrMulligansClosed is returned by MulliganExileHand outside the
// opening-hand window: the clause is only "any time you could mulligan".
var ErrMulligansClosed = errors.New("game: you can only do this while deciding on your opening hand")

// ErrNoMulliganExileCard is returned by MulliganExileHand when the named
// card is not in the seat's hand, or does not have the clause.
var ErrNoMulliganExileCard = errors.New("game: that card is not in your hand, or does not let you exile your hand")

// CatalogMulliganExileHand reports whether a card's catalog row declares
// Serum Powder's clause (CardDef.MulliganExileHand). Installed at init;
// a game-package test can replace it without importing the catalog.
var CatalogMulliganExileHand func(key string) bool

// mulliganExileHandCardLocked returns the first card in p's hand that
// declares the clause, or uuid.Nil. Caller must hold g.mu.
func mulliganExileHandCardLocked(p *Player) uuid.UUID {
	if CatalogMulliganExileHand == nil || p == nil || p.Hand == nil {
		return uuid.Nil
	}
	for i := range p.Hand.Cards {
		c := &p.Hand.Cards[i]
		if CatalogMulliganExileHand(catalogKeyOf(c)) {
			return c.InstanceID
		}
	}
	return uuid.Nil
}

// handCardHasMulliganExileLocked: cardID is in p's hand and declares the
// clause. Caller must hold g.mu.
func handCardHasMulliganExileLocked(p *Player, cardID uuid.UUID) bool {
	if CatalogMulliganExileHand == nil || p.Hand == nil {
		return false
	}
	for i := range p.Hand.Cards {
		if c := &p.Hand.Cards[i]; c.InstanceID == cardID {
			return CatalogMulliganExileHand(catalogKeyOf(c))
		}
	}
	return false
}

// MulliganExileHandOfferLocked returns the card the seat may exile its
// hand with right now, or uuid.Nil when it may not: the same gates
// MulliganExileHand checks, for the legal-move enumerator, which already
// holds the lock (#544: the enumerator and the engine answer the same
// question). Caller must hold g.mu (read is enough).
func (g *Game) MulliganExileHandOfferLocked(p *Player) uuid.UUID {
	if p == nil || g.State != StateActive || !g.MulligansOpen || g.OpeningRoll != nil ||
		g.PendingDealSeat != nil || g.BackupHandsOpenLocked() {
		return uuid.Nil
	}
	if p.Eliminated || p.HandKept || g.MulliganDeciderLocked() != p.Seat || !g.MulliganAllowedLocked(p) {
		return uuid.Nil
	}
	return mulliganExileHandCardLocked(p)
}

// MulliganExileHand is Serum Powder's clause, taken by playerID with the
// card cardID from its hand: exile the whole hand, then draw that many
// cards. Refused out of turn and outside the window like Mulligan, and
// when cardID is not a card in the hand that declares the clause.
func (g *Game) MulliganExileHand(playerID, cardID uuid.UUID) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	if g.OpeningRoll != nil {
		// ADR 0121 §1: no hand has been dealt yet.
		return ErrOpeningRollOpen
	}
	if g.PendingDealSeat != nil || g.BackupHandsOpenLocked() {
		// ADR 0227: nor while the deal waits ("Before taking mulligans").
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
		// CR 103.5: decisions go in turn order.
		return ErrNotYourMulligan
	}
	if !g.MulliganAllowedLocked(p) {
		// "Any time you could mulligan": not once the engine offers no
		// further mulligan (ADR 0168 decision 1).
		return ErrNoMoreMulligans
	}
	if !handCardHasMulliganExileLocked(p, cardID) {
		return ErrNoMulliganExileCard
	}
	g.mulliganExileHandLocked(p)
	return nil
}

// mulliganExileHandLocked exiles every card in p's hand and draws as
// many as left it. Caller must hold g.mu and has checked the gates.
func (g *Game) mulliganExileHandLocked(p *Player) {
	hand := make([]uuid.UUID, 0, len(p.Hand.Cards))
	for i := range p.Hand.Cards {
		hand = append(hand, p.Hand.Cards[i].InstanceID)
	}
	exiled := 0
	for _, id := range hand {
		if err := g.ExileCardForEffect(id); err != nil {
			continue
		}
		if !p.Hand.Contains(id) {
			exiled++
		}
	}
	// "Then draw that many cards": the opening hand's own draw, as the
	// window's mulligan deals it (no step, no turn, nothing to see it).
	for range exiled {
		if p.Library.Size() == 0 {
			break
		}
		c, _ := p.Library.PopTop()
		p.Hand.PushTop(c)
		g.markCardKnownInZoneLocked(p.Hand, c.InstanceID)
	}
}
