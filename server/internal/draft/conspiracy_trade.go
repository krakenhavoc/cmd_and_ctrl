package draft

import (
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
)

// Deal Broker (#6102, ADR 0227 as amended, §12):
//
//	"Draft this card face up.
//	 Immediately after the draft, you may reveal a card in your card
//	 pool. Each other player may offer you one card in their card pool in
//	 exchange. You may accept any one offer."
//
// One trade per Deal Broker drafted, in seat order, each in three
// stages: its drafter reveals a card or declines; every other seat offers
// one card of its pool or none; the drafter accepts one offer or none, and
// the two cards change pools. The trades run at the start of the build
// (the first moment "after the draft"), beside it: a seat may submit a
// deck meanwhile, and a deck a trade takes a card out of must be built
// again. Anything still open when the build ends is declined. A bot
// answers at once: as a drafter it reveals nothing, and as another seat
// it offers the card of its pool it rates lowest.

// The stages of a trade.
const (
	tradeReveal = iota
	tradeOffers
	tradeAccept
	tradeDone
)

type trade struct {
	id     int
	broker int
	stage  int
	// revealed is the drafter's revealed card's ID.
	revealed string
	// offers is each other seat's offer by seat: a card ID, or "" for
	// none; answered marks the seats that have answered.
	offers   map[int]string
	answered map[int]bool
}

// draftTradeState is the part of a draft this file owns.
type draftTradeState struct {
	trades []*trade
}

// ErrBadTrade refuses a draft_trade answer.
var ErrBadTrade = errors.New("draft: that is not an answer this seat can give to the trade")

// TradeAnswer is one seat's answer to the open trade: a card of its pool
// (the reveal, or an offer), a seat whose offer it accepts, or none.
type TradeAnswer struct {
	Trade   int
	Card    string
	Seat    int
	Decline bool
}

// TradeView is the open trade as the viewer sees it.
type TradeView struct {
	ID     int `json:"id"`
	Broker int `json:"broker"`
	// Stage is reveal, offers or accept.
	Stage string `json:"stage"`
	// Revealed is the drafter's revealed card: every seat sees it.
	Revealed *Card `json:"revealed,omitempty"`
	// Offers is the offers made, shown to the drafter at the accept
	// stage; a seat that offered sees its own.
	Offers []OfferView `json:"offers,omitempty"`
	// Act says the viewer must answer now.
	Act bool `json:"act,omitempty"`
}

// OfferView is one seat's offer.
type OfferView struct {
	Seat int  `json:"seat"`
	Card Card `json:"card"`
}

// startTrades opens a trade for each Deal Broker drafted, as the build
// begins, and lets bots answer.
func (d *Draft) startTrades() {
	for i, s := range d.seats {
		for _, c := range s.picks {
			if t, ok := textOf(c); ok && t.broker {
				d.trades = append(d.trades, &trade{id: len(d.trades) + 1, broker: i,
					offers: map[int]string{}, answered: map[int]bool{}})
			}
		}
	}
	d.settleTrades()
}

// openTrade is the trade being made, nil when none is.
func (d *Draft) openTrade() *trade {
	for _, t := range d.trades {
		if t.stage != tradeDone {
			return t
		}
	}
	return nil
}

func (d *Draft) cardIn(seat int, id string) (Card, bool) {
	for _, c := range d.seats[seat].picks {
		if c.ID == id {
			return c, true
		}
	}
	return Card{}, false
}

// Trade answers the open trade for the seat.
func (d *Draft) Trade(seatID uuid.UUID, a TradeAnswer, _ time.Time) error {
	i, s := d.seat(seatID)
	if s == nil {
		return ErrNoSuchSeat
	}
	t := d.openTrade()
	if t == nil || t.id != a.Trade || d.Phase() != PhaseBuilding {
		return ErrBadTrade
	}
	if err := d.answerTrade(t, i, a); err != nil {
		return err
	}
	d.settleTrades()
	return nil
}

func (d *Draft) answerTrade(t *trade, seat int, a TradeAnswer) error {
	switch t.stage {
	case tradeReveal:
		if seat != t.broker {
			return ErrBadTrade
		}
		if a.Decline {
			t.stage = tradeDone
			break
		}
		if _, ok := d.cardIn(seat, a.Card); !ok {
			return ErrBadTrade
		}
		t.revealed, t.stage = a.Card, tradeOffers
	case tradeOffers:
		if seat == t.broker || t.answered[seat] {
			return ErrBadTrade
		}
		if !a.Decline {
			if _, ok := d.cardIn(seat, a.Card); !ok {
				return ErrBadTrade
			}
			t.offers[seat] = a.Card
		}
		t.answered[seat] = true
		if len(t.answered) == len(d.seats)-1 {
			t.stage = tradeAccept
			if len(t.offers) == 0 {
				t.stage = tradeDone
			}
		}
	case tradeAccept:
		if seat != t.broker {
			return ErrBadTrade
		}
		if !a.Decline {
			if _, ok := t.offers[a.Seat]; !ok {
				return ErrBadTrade
			}
			d.swap(t.broker, t.revealed, a.Seat, t.offers[a.Seat])
		}
		t.stage = tradeDone
	default:
		return ErrBadTrade
	}
	d.seq++
	return nil
}

// swap exchanges two cards between two pools, and has any deck that
// played one of them built again.
func (d *Draft) swap(a int, aCard string, b int, bCard string) {
	ca, _ := d.cardIn(a, aCard)
	cb, _ := d.cardIn(b, bCard)
	pa, pb := &d.seats[a].picks, &d.seats[b].picks
	*pa = slices.DeleteFunc(*pa, func(c Card) bool { return c.ID == aCard })
	*pb = slices.DeleteFunc(*pb, func(c Card) bool { return c.ID == bCard })
	*pa = append(*pa, cb)
	*pb = append(*pb, ca)
	for _, seat := range []int{a, b} {
		p := d.play
		if p == nil || !p.built[seat] || d.checkDeck(d.seats[seat].picks, p.decks[seat]) == nil {
			continue
		}
		if d.seats[seat].Bot || p.auto[seat] {
			d.autoBuild(seat)
		} else {
			p.built[seat] = false
		}
	}
}

// settleTrades lets bots answer, as far as the trades go without a person.
func (d *Draft) settleTrades() {
	for {
		t := d.openTrade()
		if t == nil {
			return
		}
		progressed := false
		switch t.stage {
		case tradeReveal, tradeAccept:
			if d.seats[t.broker].Bot {
				_ = d.answerTrade(t, t.broker, TradeAnswer{Trade: t.id, Decline: true})
				progressed = true
			}
		case tradeOffers:
			for i, s := range d.seats {
				if i == t.broker || t.answered[i] || !s.Bot {
					continue
				}
				_ = d.answerTrade(t, i, d.botOffer(i, t))
				progressed = true
			}
		}
		if !progressed {
			return
		}
	}
}

// botOffer is the card of a bot's pool it rates lowest, never a basic
// land; none when it has none.
func (d *Draft) botOffer(seat int, t *trade) TradeAnswer {
	r := defaultRater()
	var best *Card
	for k := range d.seats[seat].picks {
		c := &d.seats[seat].picks[k]
		if c.Basic {
			continue
		}
		if best == nil || r.Rating(*c) < r.Rating(*best) {
			best = c
		}
	}
	if best == nil {
		return TradeAnswer{Trade: t.id, Decline: true}
	}
	return TradeAnswer{Trade: t.id, Card: best.ID}
}

// closeTrades declines everything still open: the build is over.
func (d *Draft) closeTrades() {
	for _, t := range d.trades {
		t.stage = tradeDone
	}
}

// tradeViewFor is the open trade as a seat sees it, nil when none is.
func (d *Draft) tradeViewFor(seat int) *TradeView {
	t := d.openTrade()
	if t == nil || d.Phase() != PhaseBuilding {
		return nil
	}
	v := &TradeView{ID: t.id, Broker: t.broker, Stage: [...]string{"reveal", "offers", "accept"}[t.stage]}
	if t.revealed != "" {
		if c, ok := d.cardIn(t.broker, t.revealed); ok {
			c.Rating = nil
			v.Revealed = &c
		}
	}
	for s, id := range t.offers {
		if seat != t.broker && seat != s {
			continue
		}
		if c, ok := d.cardIn(s, id); ok {
			c.Rating = nil
			v.Offers = append(v.Offers, OfferView{Seat: s, Card: c})
		}
	}
	slices.SortFunc(v.Offers, func(a, b OfferView) int { return a.Seat - b.Seat })
	switch t.stage {
	case tradeReveal, tradeAccept:
		v.Act = seat == t.broker
	case tradeOffers:
		v.Act = seat != t.broker && !t.answered[seat]
	}
	return v
}
