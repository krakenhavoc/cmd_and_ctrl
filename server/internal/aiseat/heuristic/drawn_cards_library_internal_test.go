package heuristic

import (
	"fmt"
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drawn_cards_library_internal_test.go — #8803 (Config.
// DrawnCardsReadLibrary, drawn_cards_library.go): a card the bot draws is
// priced by the lands its own library still holds, and nothing another
// seat has moves the price.

// landDeck is `lands` Forests and Bears of mana value 2 to make 99.
func landDeck(lands int) []aiseat.DeckCard {
	return []aiseat.DeckCard{
		{Name: "Forest", Land: true, Count: lands},
		{Name: "Bear", ManaValue: 2, Count: 99 - lands},
	}
}

// drawState is topEndState's board (five Forests out, two Bears in hand,
// a library of 89) with a hand-size cap, so the draws fit in the hand.
func drawState(t *testing.T, deck []aiseat.DeckCard) (*Policy, aiseat.Input) {
	t.Helper()
	p, in := topEndState(t, deck)
	p.cfg.DrawnCardsReadLibrary = true
	in.View.Seats[0].MaxHandSize = 7
	return p, in
}

func TestDrawnCardsReadTheOwnLibrarysLands(t *testing.T) {
	cases := []struct {
		name string
		deck []aiseat.DeckCard
		want float64 // the factor on Weights.Hand
	}{
		// 55 Forests left of 92, scaled to 89: ℓ ≈ 0.60. Five sources
		// and only two-drops, so a land is a late one (a = 0.25):
		// (0.40 + 0.60 × 0.25) / (0.64 + 0.36 × 0.25) ≈ 0.755.
		{"a library of 60% lands", landDeck(60), 0.755},
		// 15 left of 92: ℓ ≈ 0.16, ≈ 1.20.
		{"a library of 16% lands", landDeck(20), 1.203},
		// 31 left of 92: ℓ ≈ 0.34, about the flat price.
		{"a precon's share", landDeck(36), 1.019},
		{"no list told", nil, 1},
	}
	for _, c := range cases {
		p, in := drawState(t, c.deck)
		st := p.newState(in)
		got := p.drawnCardShare(st, 1)
		if math.Abs(got-c.want) > 0.005 {
			t.Errorf("%s: drawnCardShare = %.3f, want %.3f", c.name, got, c.want)
		}
		if v, want := p.drawsValue(st, 2, nil), 2*st.w.Hand*got; math.Abs(v-want) > 1e-9 {
			t.Errorf("%s: drawsValue(2) = %.3f, want %.3f", c.name, v, want)
		}
	}
}

// TestDrawnCardsLandStillWanted: with two Forests out a land is still
// wanted (a = 1.25), so a land-rich library makes a draw worth a little
// more, not less.
func TestDrawnCardsLandStillWanted(t *testing.T) {
	p, in := drawState(t, landDeck(60))
	in.View.Battlefield.Cards = in.View.Battlefield.Cards[:2]
	in.View.Seats[0].Library.Count = 92
	st := p.newState(in)
	if got := p.drawnCardShare(st, 1); got <= 1 {
		t.Errorf("lands still wanted: drawnCardShare = %.3f, want above 1", got)
	}
}

// TestDrawnCardsReadAKnownTopCard: a Forest the bot left on top is a
// certain land, whatever the rest of the library holds.
func TestDrawnCardsReadAKnownTopCard(t *testing.T) {
	p, in := drawState(t, landDeck(20))
	p.cfg.KnownLibraryCards = true
	lib := &in.View.Seats[0].Library
	lib.Cards = make([]protocol.CardView, lib.Count)
	for i := range lib.Cards {
		lib.Cards[i] = protocol.CardView{InstanceID: fmt.Sprintf("l%02d", i), Owner: libMe}
	}
	// The last card of the library is its top.
	top := len(lib.Cards) - 1
	lib.Cards[top] = protocol.CardView{InstanceID: lib.Cards[top].InstanceID, Name: "Forest", Owner: libMe, TypeLine: "Basic Land — Forest", KnownByYou: true}
	st := p.newState(in)
	got := p.drawnCardShare(st, 1)
	// ℓ = 1: 0.25 / 0.73 ≈ 0.342.
	if math.Abs(got-0.342) > 0.005 {
		t.Errorf("a Forest known on top: drawnCardShare = %.3f, want 0.342", got)
	}
}

// TestRevealedLandsKeepTheirPrice: the lands a reveal puts in hand are
// lands already; the library's share does not price them again.
func TestRevealedLandsKeepTheirPrice(t *testing.T) {
	p, in := drawState(t, landDeck(60))
	st := p.newState(in)
	if got, want := p.drawsValueAt(st, 1, nil, 1), st.w.Hand; math.Abs(got-want) > 1e-9 {
		t.Errorf("drawsValueAt(q = 1) = %.3f, want Weights.Hand %.3f", got, want)
	}
}

func TestDrawnCardsNeedTheSwitchAndTheModel(t *testing.T) {
	p, in := drawState(t, landDeck(60))
	p.cfg.DrawnCardsReadLibrary = false
	if got := p.drawnCardShare(p.newState(in), 1); got != 1 {
		t.Errorf("switch off: %.3f, want 1", got)
	}
	p, in = drawState(t, landDeck(60))
	p.cfg.DrawsReadOwnLibrary = false
	if got := p.drawnCardShare(p.newState(in), 1); got != 1 {
		t.Errorf("no model: %.3f, want 1", got)
	}
	// Off in both until a measurement shows it helps (#8803).
	if BaselineConfig().DrawnCardsReadLibrary || DefaultConfig().DrawnCardsReadLibrary {
		t.Error("want the switch off in BaselineConfig and DefaultConfig")
	}
}

// TestDrawnCardsReadNothingOfAnotherSeat: an opponent's lands in its
// library (were the view ever to carry it), hand, graveyard, the
// battlefield, the stack and exile are not the bot's library, and a list
// told for another seat is not read.
func TestDrawnCardsReadNothingOfAnotherSeat(t *testing.T) {
	p, in := drawState(t, landDeck(36))
	before := p.drawnCardShare(p.newState(in), 1)
	lands := func(n int, zone string) []protocol.CardView {
		out := make([]protocol.CardView, n)
		for i := range out {
			out[i] = protocol.CardView{InstanceID: fmt.Sprintf("%s%d", zone, i), Name: "Forest", Owner: libOpp, Controller: libOpp,
				TypeLine: "Basic Land — Forest", KnownByYou: true}
		}
		return out
	}
	opp := &in.View.Seats[1]
	opp.Library.Cards = lands(30, "lib")
	opp.Hand.Cards = lands(4, "hand")
	opp.Graveyard.Cards = lands(6, "gy")
	in.View.Stack.Cards = lands(1, "stack")
	in.View.Exile.Cards = lands(5, "ex")
	if after := p.drawnCardShare(p.newState(in), 1); after != before {
		t.Errorf("an opponent's lands moved the share: %.4f → %.4f", before, after)
	}
	p, in = drawState(t, nil)
	p.SetOwnDeck(uuid.MustParse(libOpp), landDeck(60))
	if got := p.drawnCardShare(p.newState(in), 1); got != 1 {
		t.Errorf("a list told for another seat was read: %.3f, want 1", got)
	}
}
