package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// mulligan_exile_hand_test.go — Serum Powder's clause (#6126): the
// mulligan window's third answer.

const powderTestOracle = "test-serum-powder"

// powderTable is a four-seat table in its mulligan window, starting seat
// 0, with the catalog answering powderTestOracle with the clause and a
// Powder put into seat `holder`'s hand in place of its first card (the
// replaced card goes to the bottom of the library, so the hand stays
// seven). It returns the Powder's instance ID.
func powderTable(t *testing.T, holder int) (*Game, uuid.UUID) {
	t.Helper()
	prev := CatalogMulliganExileHand
	CatalogMulliganExileHand = func(key string) bool {
		if key == powderTestOracle {
			return true
		}
		return prev != nil && prev(key)
	}
	t.Cleanup(func() { CatalogMulliganExileHand = prev })
	g := startMulliganTable(t, 4, 0)
	p := g.Seats[holder]
	old := p.Hand.Cards[0]
	powder := Card{InstanceID: uuid.New(), Name: "Serum Powder", TypeLine: "Artifact", OracleID: powderTestOracle, Owner: p.ID, Controller: p.ID}
	p.Hand.Cards[0] = powder
	p.Library.PushBottom(old)
	return g, powder.InstanceID
}

func powderHandIDs(p *Player) map[uuid.UUID]bool {
	out := make(map[uuid.UUID]bool, len(p.Hand.Cards))
	for _, c := range p.Hand.Cards {
		out[c.InstanceID] = true
	}
	return out
}

// The deciding seat exiles its hand, Powder and all, draws that many off
// the top of its library, and decides again: no mulligan counted, no
// round answered.
func TestMulliganExileHandExilesTheHandAndDrawsThatMany(t *testing.T) {
	g, powder := powderTable(t, 0)
	p := g.Seats[0]
	before := powderHandIDs(p)
	size := len(p.Hand.Cards)
	libBefore := p.Library.Size()
	exileBefore := g.Exile.Size()
	top := make([]uuid.UUID, size)
	for i := range size {
		top[i] = p.Library.Cards[len(p.Library.Cards)-1-i].InstanceID
	}
	if got := g.MulliganExileHandOfferLocked(p); got != powder {
		t.Fatalf("offer = %v, want the Powder %v", got, powder)
	}

	if err := g.MulliganExileHand(p.ID, powder); err != nil {
		t.Fatalf("MulliganExileHand: %v", err)
	}

	if len(p.Hand.Cards) != size {
		t.Fatalf("hand has %d cards, want %d", len(p.Hand.Cards), size)
	}
	for id := range before {
		if p.Hand.Contains(id) {
			t.Fatalf("card %v is still in the hand", id)
		}
		if !g.Exile.Contains(id) {
			t.Fatalf("card %v is not in exile", id)
		}
	}
	if g.Exile.Size() != exileBefore+size {
		t.Fatalf("exile has %d cards, want %d", g.Exile.Size(), exileBefore+size)
	}
	for _, id := range top {
		if !p.Hand.Contains(id) {
			t.Fatalf("library top card %v was not drawn: the draw is off the top, unshuffled", id)
		}
	}
	if p.Library.Size() != libBefore-size {
		t.Fatalf("library has %d cards, want %d", p.Library.Size(), libBefore-size)
	}
	if p.MulligansTaken != 0 || p.HandKept || p.MulliganDecided {
		t.Fatalf("taken %d, kept %v, decided %v: want a fresh decision with no mulligan counted",
			p.MulligansTaken, p.HandKept, p.MulliganDecided)
	}
	wantDecider(t, g, 0)
	if got := g.MulliganBottomCountLocked(p); got != 0 {
		t.Fatalf("bottom count %d, want 0: the Powder is not a mulligan", got)
	}
	// The Powder is gone with the hand, so nothing is offered now.
	if got := g.MulliganExileHandOfferLocked(p); got != uuid.Nil {
		t.Fatalf("offer after the Powder left = %v, want none", got)
	}
	if err := g.MulliganExileHand(p.ID, powder); !errors.Is(err, ErrNoMulliganExileCard) {
		t.Fatalf("second use of an exiled Powder: %v, want ErrNoMulliganExileCard", err)
	}
	// The seat keeps on its new hand and the turn passes on.
	keep(t, g, 0)
	wantDecider(t, g, 1)
}

// "In addition to taking mulligans": after a mulligan the Powder still
// works, and the London mulligan's bottom count is the mulligans taken,
// not the Powders.
func TestMulliganExileHandAfterAMulliganKeepsTheBottomCount(t *testing.T) {
	g, _ := powderTable(t, 1)
	keep(t, g, 0)
	p := g.Seats[1]
	// Two-mulligan cost: seat 1 mulligans in round one and round two.
	mulligan(t, g, 1)
	keep(t, g, 2)
	keep(t, g, 3)
	mulligan(t, g, 1)
	wantDecider(t, g, 1)
	powder := Card{InstanceID: uuid.New(), Name: "Serum Powder", TypeLine: "Artifact", OracleID: powderTestOracle, Owner: p.ID, Controller: p.ID}
	p.Library.PushBottom(p.Hand.Cards[0])
	p.Hand.Cards[0] = powder
	wantBottom := g.MulliganBottomCountLocked(p)
	if err := g.MulliganExileHand(p.ID, powder.InstanceID); err != nil {
		t.Fatalf("MulliganExileHand: %v", err)
	}
	if p.MulligansTaken != 2 {
		t.Fatalf("mulligans taken %d, want 2", p.MulligansTaken)
	}
	if got := g.MulliganBottomCountLocked(p); got != wantBottom {
		t.Fatalf("bottom count %d, want %d", got, wantBottom)
	}
	wantDecider(t, g, 1)
}

// Only the seat whose decision it is, only with a Powder in its own
// hand, only inside the window.
func TestMulliganExileHandIsRefusedOutOfTurnAndWithoutThePowder(t *testing.T) {
	g, powder := powderTable(t, 1)
	holder := g.Seats[1]
	if got := g.MulliganExileHandOfferLocked(holder); got != uuid.Nil {
		t.Fatalf("offered to seat 1 while seat 0 decides: %v", got)
	}
	if err := g.MulliganExileHand(holder.ID, powder); !errors.Is(err, ErrNotYourMulligan) {
		t.Fatalf("out of turn: %v, want ErrNotYourMulligan", err)
	}
	// Seat 0 has no Powder: it cannot borrow seat 1's.
	if got := g.MulliganExileHandOfferLocked(g.Seats[0]); got != uuid.Nil {
		t.Fatalf("offered to seat 0 with no Powder: %v", got)
	}
	if err := g.MulliganExileHand(g.Seats[0].ID, powder); !errors.Is(err, ErrNoMulliganExileCard) {
		t.Fatalf("another seat's Powder: %v, want ErrNoMulliganExileCard", err)
	}
	// A card in hand without the clause is refused too.
	if err := g.MulliganExileHand(g.Seats[0].ID, g.Seats[0].Hand.Cards[0].InstanceID); !errors.Is(err, ErrNoMulliganExileCard) {
		t.Fatalf("a card without the clause: %v, want ErrNoMulliganExileCard", err)
	}
	keep(t, g, 0)
	if got := g.MulliganExileHandOfferLocked(holder); got != powder {
		t.Fatalf("seat 1's turn: offer %v, want the Powder", got)
	}
	keep(t, g, 1)
	if err := g.MulliganExileHand(holder.ID, powder); !errors.Is(err, ErrMulligansClosed) {
		t.Fatalf("after keeping: %v, want ErrMulligansClosed", err)
	}
	keep(t, g, 2)
	keep(t, g, 3)
	if g.MulligansOpen {
		t.Fatal("window still open after every seat kept")
	}
	if got := g.MulliganExileHandOfferLocked(holder); got != uuid.Nil {
		t.Fatalf("offered after the window closed: %v", got)
	}
}
