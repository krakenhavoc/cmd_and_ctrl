package draft

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// Deal Broker: "Immediately after the draft, you may reveal a card in your
// card pool. Each other player may offer you one card in their card pool
// in exchange. You may accept any one offer." (#6102)

// brokerDraft drafts a two-seat draft to the end, seat 0 taking the Deal
// Broker with its first pick, and returns it in its build.
func brokerDraft(t *testing.T) (*Draft, []uuid.UUID) {
	t.Helper()
	d, seats := conspiracyDraft(t, packWith("Deal Broker"))
	pickNamed(t, d, seats[0], "Deal Broker")
	for d.State() == StatePicking {
		for _, id := range seats {
			if d.Take(id) > 0 {
				if err := d.Pick(id, firstCards(d, id), t0); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if d.Phase() != PhaseBuilding {
		t.Fatalf("phase %s, want building", d.Phase())
	}
	return d, seats
}

func TestDealBrokerTradesACard(t *testing.T) {
	d, seats := brokerDraft(t)
	v0, _ := d.ViewFor(seats[0], t0, nil)
	v1, _ := d.ViewFor(seats[1], t0, nil)
	if v0.Trade == nil || v0.Trade.Stage != "reveal" || !v0.Trade.Act || v1.Trade == nil || v1.Trade.Act {
		t.Fatalf("trade views %+v / %+v", v0.Trade, v1.Trade)
	}
	id := v0.Trade.ID
	mine := notBroker(d, seats[0]).ID
	theirs := d.Pool(seats[1])[0]
	if err := d.Trade(seats[1], TradeAnswer{Trade: id, Card: theirs.ID}, t0); !errors.Is(err, ErrBadTrade) {
		t.Fatalf("an offer before the reveal = %v", err)
	}
	if err := d.Trade(seats[0], TradeAnswer{Trade: id, Card: theirs.ID}, t0); !errors.Is(err, ErrBadTrade) {
		t.Fatalf("revealing another seat's card = %v", err)
	}
	if err := d.Trade(seats[0], TradeAnswer{Trade: id, Card: mine}, t0); err != nil {
		t.Fatal(err)
	}
	v1, _ = d.ViewFor(seats[1], t0, nil)
	if v1.Trade.Revealed == nil || v1.Trade.Revealed.ID != mine || !v1.Trade.Act {
		t.Fatalf("seat 1 sees %+v", v1.Trade)
	}
	if err := d.Trade(seats[1], TradeAnswer{Trade: id, Card: theirs.ID}, t0); err != nil {
		t.Fatal(err)
	}
	if err := d.Trade(seats[0], TradeAnswer{Trade: id, Seat: 1}, t0); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(d.Pool(seats[0]), func(c Card) bool { return c.ID == theirs.ID }) ||
		!slices.ContainsFunc(d.Pool(seats[1]), func(c Card) bool { return c.ID == mine }) {
		t.Fatal("the cards did not change pools")
	}
	if v, _ := d.ViewFor(seats[0], t0, nil); v.Trade != nil {
		t.Fatal("the trade is still open")
	}
}

// Declining to reveal ends the trade, and nothing moves.
func TestDealBrokerMayDecline(t *testing.T) {
	d, seats := brokerDraft(t)
	v, _ := d.ViewFor(seats[0], t0, nil)
	before := len(d.Pool(seats[0]))
	if err := d.Trade(seats[0], TradeAnswer{Trade: v.Trade.ID, Decline: true}, t0); err != nil {
		t.Fatal(err)
	}
	if v, _ := d.ViewFor(seats[0], t0, nil); v.Trade != nil || len(d.Pool(seats[0])) != before {
		t.Fatal("declining did not end the trade cleanly")
	}
}

// A bot offers its lowest-rated card at once.
func TestABotOffersToADealBroker(t *testing.T) {
	d, seats := brokerDraft(t)
	if err := d.Leave(seats[1], t0); err != nil {
		t.Fatal(err)
	}
	v, _ := d.ViewFor(seats[0], t0, nil)
	if err := d.Trade(seats[0], TradeAnswer{Trade: v.Trade.ID, Card: notBroker(d, seats[0]).ID}, t0); err != nil {
		t.Fatal(err)
	}
	v, _ = d.ViewFor(seats[0], t0, nil)
	if v.Trade == nil || v.Trade.Stage != "accept" || len(v.Trade.Offers) != 1 || v.Trade.Offers[0].Seat != 1 {
		t.Fatalf("trade %+v, want the bot's offer to accept", v.Trade)
	}
}

// A deck that played a traded-away card must be built again.
func TestATradeUnbuildsADeckThatPlayedTheCard(t *testing.T) {
	d, seats := brokerDraft(t)
	v, _ := d.ViewFor(seats[0], t0, nil)
	mine := notBroker(d, seats[0]).ID
	deck := LimitedDeck{Main: []string{mine}, Basics: map[string]int{"Forest": 39}}
	if err := d.SubmitDeck(seats[0], deck, t0); err != nil {
		t.Fatal(err)
	}
	id := v.Trade.ID
	if err := d.Trade(seats[0], TradeAnswer{Trade: id, Card: mine}, t0); err != nil {
		t.Fatal(err)
	}
	if err := d.Trade(seats[1], TradeAnswer{Trade: id, Card: d.Pool(seats[1])[0].ID}, t0); err != nil {
		t.Fatal(err)
	}
	if err := d.Trade(seats[0], TradeAnswer{Trade: id, Seat: 1}, t0); err != nil {
		t.Fatal(err)
	}
	if d.play.built[0] {
		t.Fatal("a deck that played the traded card is still built")
	}
}

// notBroker is the first card of a seat's pool that is not the Deal Broker.
func notBroker(d *Draft, seat uuid.UUID) Card {
	for _, c := range d.Pool(seat) {
		if c.Name != "Deal Broker" {
			return c
		}
	}
	return Card{}
}
