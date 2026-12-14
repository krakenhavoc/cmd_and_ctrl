package heuristic_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// gift_price_test.go is #3615's price of a promised gift (gift_price.go,
// CR 702.174). Each test's answer changes with Config.PriceGifts.

// giftSpell is a sorcery with one gift cost, labelled as printed.
func giftSpell(id, name, gift string) protocol.CardView {
	c := spell(id, 0, name, "{1}{G}")
	c.TypeLine = "Sorcery"
	c.OptionalCosts = []protocol.OptionalCostView{{
		Index: 0, Key: "gift", Label: gift, MaxTimes: 1, ChoosesOpponent: true,
		OpponentOptions: []string{seatID(1).String(), seatID(2).String(), seatID(3).String()},
	}}
	return c
}

// giftCast is the cast promising the gift to seat `to`; to < 0 promises
// none.
func giftCast(t *testing.T, id, label string, to int, targets ...map[string]string) legal.Move {
	params := map[string]any{"instance_id": id, "from_zone": "hand", "targets": targets}
	if to >= 0 {
		params["optional_costs"] = []int{0}
		params["gift_opponent"] = seatID(to).String()
	}
	return legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: label, Source: uuid.MustParse(id), Params: mustJSON(t, params),
	}
}

func artifact(id string, controller int, name string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: name, TypeLine: "Artifact",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}{C}"}}}
}

func withoutGiftPrice() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceGifts = false
	return heuristic.NewWithConfig(cfg)
}

// giftTable is four seats: seat 1 leads with two Dragons, seat 2 has a
// Bear, seat 3 has nothing. Seats 1 and 2 each have a Sol Ring, the
// targets a Wear Down picks.
func giftTable(hand protocol.CardView) protocol.GameView {
	board := append(manaLands(3, 0, 100),
		creature(cardID(11), 1, "Shivan Dragon", 5, 5), creature(cardID(12), 1, "Shivan Dragon", 5, 5),
		creature(cardID(21), 2, "Grizzly Bears", 2, 2),
		artifact(cardID(31), 1, "Sol Ring"), artifact(cardID(32), 2, "Sol Ring"))
	return newView([]protocol.PlayerView{
		newSeat(0, withHand(hand)), newSeat(1), newSeat(2), newSeat(3),
	}, withBattlefield(board...), withTurn(5, 0, "precombat_main"))
}

// Wear Down promised destroys both Sol Rings for a card to an opponent.
// The bot promises it, to the seat it helps least (seat 3, with no
// board), not the first seat listed (seat 1, the leader).
func TestAGiftGoesToTheOpponentItHelpsLeast(t *testing.T) {
	id := cardID(1)
	v := giftTable(giftSpell(id, "Wear Down", "Gift a card"))
	plain := giftCast(t, id, "Wear Down at seat 1's Sol Ring", -1, cardTarget(cardID(31)))
	var moves []legal.Move
	moves = append(moves, passMove(0), plain)
	for to := 1; to <= 3; to++ {
		moves = append(moves, giftCast(t, id, "Wear Down gifting seat "+string(rune('0'+to)), to,
			cardTarget(cardID(31)), cardTarget(cardID(32))))
	}
	in := input(0, v, moves...)
	if got := in.Moves[decide(t, heuristic.New(), in).Index].Label; got != "Wear Down gifting seat 3" {
		t.Errorf("chose %q, want the gift to seat 3, the opponent with no board", got)
	}
	if got := in.Moves[decide(t, withoutGiftPrice(), in).Index].Label; got != "Wear Down gifting seat 1" {
		t.Errorf("PriceGifts off chose %q, want the old answer: the first seat listed", got)
	}
	// The leader's gift costs more than the others'.
	p := heuristic.New()
	if lead, last := rankValue(t, p, in, "Wear Down gifting seat 1"), rankValue(t, p, in, "Wear Down gifting seat 3"); lead >= last {
		t.Errorf("a card for the leader (%.3f) priced no lower than one for the seat with nothing (%.3f)", lead, last)
	}
}

// A promise that buys nothing the bot can price is not made: the plain
// cast keeps the card from an opponent.
func TestAGiftThatBuysNothingIsNotPromised(t *testing.T) {
	for _, gift := range []string{"Gift a card", "Gift a Treasure", "Gift an extra turn", "Gift an Octopus"} {
		t.Run(gift, func(t *testing.T) {
			id := cardID(1)
			v := giftTable(giftSpell(id, "Wear Down", gift))
			promised := giftCast(t, id, "promised", 3, cardTarget(cardID(31)))
			plain := giftCast(t, id, "plain", -1, cardTarget(cardID(31)))
			in := input(0, v, passMove(0), promised, plain)
			if got := in.Moves[decide(t, heuristic.New(), in).Index].Label; got != "plain" {
				t.Errorf("chose %q, want the plain cast", got)
			}
			if got := in.Moves[decide(t, withoutGiftPrice(), in).Index].Label; got != "promised" {
				t.Errorf("PriceGifts off chose %q, want the old answer: the first cast listed", got)
			}
		})
	}
}

// What the gift is moves its price: an extra turn costs more than a
// card, a card more than a Treasure.
func TestAGiftIsPricedByWhatItGives(t *testing.T) {
	price := func(gift string) float64 {
		id := cardID(1)
		v := giftTable(giftSpell(id, "Wear Down", gift))
		promised := giftCast(t, id, "promised", 3, cardTarget(cardID(31)))
		plain := giftCast(t, id, "plain", -1, cardTarget(cardID(31)))
		in := input(0, v, passMove(0), promised, plain)
		p := heuristic.New()
		return rankValue(t, p, in, "plain") - rankValue(t, p, in, "promised")
	}
	treasure, card, turn := price("Gift a Treasure"), price("Gift a card"), price("Gift an extra turn")
	if !(0 < treasure && treasure < card && card < turn) {
		t.Errorf("gift prices: Treasure %.3f, card %.3f, extra turn %.3f; want 0 < Treasure < card < extra turn", treasure, card, turn)
	}
}
