package testsms

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const noRegretsEgretOracle = "9ee38cb1-6a7f-42b7-814b-3c633f6762ac"

func noRegretsEgretCard() game.Card {
	return game.Card{Name: "No-Regrets Egret", TypeLine: "Creature — Bird Scout", ManaCost: "{1}{U}", OracleID: noRegretsEgretOracle}
}

func TestNoRegretsEgretIsRegistered(t *testing.T) {
	s, ok := effects.Lookup(noRegretsEgretOracle)
	if !ok {
		t.Fatal("No-Regrets Egret is not registered")
	}
	if s.Completeness != effects.CompletenessFull || s.MulliganRevealLookTop != 2 || len(s.Caveats) != 0 {
		t.Fatalf("completeness %v, look %d, caveats %v", s.Completeness, s.MulliganRevealLookTop, s.Caveats)
	}
}

// The deciding seat reveals the Egret (every seat now knows it), looks at
// exactly the top two cards of its library (only it knows them, and they
// stay in the same order), and is still deciding: no mulligan was taken.
// The offer is gone while it already knows those two cards; it comes back
// after a mulligan shuffles the library.
func TestNoRegretsEgretRevealsItselfAndLooksAtTheTopTwo(t *testing.T) {
	g := effectstest.OpeningTable(t)
	p := g.Seats[0]
	hand := []game.Card{noRegretsEgretCard()}
	for range 6 {
		hand = append(hand, effectstest.FillerCard("Shock"))
	}
	ids := effectstest.HandWith(g, 0, hand...)
	egret := ids[0]
	size := p.Library.Size()
	top := []uuid.UUID{p.Library.Cards[size-1].InstanceID, p.Library.Cards[size-2].InstanceID, p.Library.Cards[size-3].InstanceID}

	// Not the deciding seat: refused.
	other := g.Seats[1]
	otherIDs := effectstest.HandWith(g, 1, noRegretsEgretCard())
	if err := g.MulliganRevealLook(other.ID, otherIDs[0]); !errors.Is(err, game.ErrNotYourMulligan) {
		t.Fatalf("out of turn: %v, want ErrNotYourMulligan", err)
	}
	// A card without the clause: refused.
	if err := g.MulliganRevealLook(p.ID, ids[1]); !errors.Is(err, game.ErrNoMulliganLookCard) {
		t.Fatalf("filler card: %v, want ErrNoMulliganLookCard", err)
	}

	var offer uuid.UUID
	g.ReadSnapshot(func() { offer = g.MulliganRevealLookOfferLocked(p) })
	if offer != egret {
		t.Fatalf("offer %v, want the Egret", offer)
	}
	if err := g.MulliganRevealLook(p.ID, egret); err != nil {
		t.Fatalf("MulliganRevealLook: %v", err)
	}
	for _, s := range g.Seats {
		if !p.Hand.Cards[indexIn(p.Hand.Cards, egret)].IsKnownTo(s.ID) {
			t.Fatalf("seat %d does not know the revealed Egret", s.Seat)
		}
	}
	for i, id := range top {
		c := p.Library.Cards[size-1-i]
		if c.InstanceID != id {
			t.Fatalf("library order changed at %d", i)
		}
		if want := i < 2; c.IsKnownTo(p.ID) != want {
			t.Fatalf("top card %d known to its owner = %v, want %v", i, c.IsKnownTo(p.ID), want)
		}
		if c.IsKnownTo(other.ID) {
			t.Fatalf("top card %d is known to another seat", i)
		}
	}
	if p.MulligansTaken != 0 || p.HandKept || g.MulliganDecider() != 0 || len(p.Hand.Cards) != 7 {
		t.Fatalf("mulligans %d, kept %v, decider %d, hand %d", p.MulligansTaken, p.HandKept, g.MulliganDecider(), len(p.Hand.Cards))
	}
	// Nothing new to see: no offer, and a second reveal is refused.
	g.ReadSnapshot(func() { offer = g.MulliganRevealLookOfferLocked(p) })
	if offer != uuid.Nil {
		t.Fatal("offered again while the top two are already known")
	}
	if err := g.MulliganRevealLook(p.ID, egret); !errors.Is(err, game.ErrNoMulliganLookCard) {
		t.Fatalf("second look: %v, want ErrNoMulliganLookCard", err)
	}
	// "You can still mulligan": the mulligan shuffles, and the seat may
	// look again on its new hand when the Egret is in it.
	if err := g.Mulligan(p.ID, 7); err != nil {
		t.Fatalf("Mulligan: %v", err)
	}
	if p.MulligansTaken != 1 {
		t.Fatalf("mulligans %d, want 1", p.MulligansTaken)
	}
	for _, s := range g.Seats[1:] {
		if err := g.KeepHand(s.ID); err != nil {
			t.Fatalf("KeepHand seat %d: %v", s.Seat, err)
		}
	}
	if g.MulliganDecider() != 0 {
		t.Fatalf("decider %d, want seat 0 on its new hand", g.MulliganDecider())
	}
	effectstest.HandWith(g, 0, noRegretsEgretCard())
	g.ReadSnapshot(func() { offer = g.MulliganRevealLookOfferLocked(p) })
	if offer == uuid.Nil {
		t.Fatal("not offered after a mulligan shuffled the library")
	}
	// Once the hand is kept the window is closed for this seat.
	if err := g.KeepHand(p.ID); err != nil {
		t.Fatalf("KeepHand: %v", err)
	}
	if err := g.MulliganRevealLook(p.ID, offer); err == nil {
		t.Fatal("look allowed after keeping")
	}
	g.ReadSnapshot(func() { offer = g.MulliganRevealLookOfferLocked(p) })
	if offer != uuid.Nil {
		t.Fatal("offered after keeping")
	}
}

func indexIn(cards []game.Card, id uuid.UUID) int {
	for i := range cards {
		if cards[i].InstanceID == id {
			return i
		}
	}
	return -1
}
