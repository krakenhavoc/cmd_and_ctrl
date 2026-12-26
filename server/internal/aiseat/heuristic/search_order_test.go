package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_order_test.go — #8154: a library search the enumerator caps at
// twelve picks offers the cards the bot prices highest.

// The live window's shape (seed 10810302, round 12): the library holds a
// land, a sorcery that does nothing in the graveyard and a big body, with
// a reanimation spell in hand. The hook ranks the body first, the price
// the pick itself gives it, and with the switch off there is no hook.
func TestSearchOrderRanksTheBestPickFirst(t *testing.T) {
	land := manaLand(cardID(1), 0, "Woodland Cemetery", "Land", "{B|G}")
	sorc := sorcery(cardID(2), 0, "Crippling Fear", "{2}{B}{B}{B}", nil)
	fatty := creature(cardID(3), 0, "Massacre Wurm", 6, 5, withCost("{3}{B}{B}{B}"))
	hand := []protocol.CardView{sorcery(cardID(21), 0, "Reanimate", "{B}", reanimateBack)}
	in := searchToYard(t, "Entomb — put a card into your graveyard", nil, hand, nil, land, sorc, fatty)

	order := heuristic.New().SearchOrder(in)
	if order == nil {
		t.Fatal("no order for an open search of the bot's")
	}
	score := func(id string) float64 { return order(legal.TargetCandidate{ID: uuid.MustParse(id)}) }
	if score(cardID(3)) <= score(cardID(2)) || score(cardID(3)) <= score(cardID(1)) {
		t.Errorf("Massacre Wurm %.2f, Crippling Fear %.2f, Woodland Cemetery %.2f: want the Wurm first",
			score(cardID(3)), score(cardID(2)), score(cardID(1)))
	}
	checkPick(t, in, heuristic.New(), "take Massacre Wurm")

	if withConfig(func(c *heuristic.Config) { c.SearchOrderByPick = false }).SearchOrder(in) != nil {
		t.Error("with the switch off the hook keeps the library's order (nil)")
	}
}

// An opponent's search, or no search at all, is not the bot's to order.
func TestSearchOrderIgnoresOtherPrompts(t *testing.T) {
	fatty := creature(cardID(3), 0, "Massacre Wurm", 6, 5, withCost("{3}{B}{B}{B}"))
	in := searchToYard(t, "Entomb — put a card into your graveyard", nil, nil, nil, fatty)
	in.View.PendingChoices[0].Chooser = seatID(1).String()
	if heuristic.New().SearchOrder(in) != nil {
		t.Error("another seat's search got an order")
	}
	in.View.PendingChoices[0].Chooser = seatID(0).String()
	in.View.PendingChoices[0].Kind = "choose_cards"
	if heuristic.New().SearchOrder(in) != nil {
		t.Error("a choose_cards prompt got a search order")
	}
}

// #8264: a look at the bot's own library that takes two (Dig Through Time)
// is ranked like a search, so legal's twelve pairs are built from the cards
// it prices highest. A look that takes one is never cut, a pick over the
// hand is not a look, and with the switch off there is no hook.
func TestLookOrderRanksALookThatTakesTwo(t *testing.T) {
	dragon := creature(cardID(1), 0, "Dragon", 6, 6)
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	shock := spell(cardID(3), 0, "Shock", "{R}")
	look := func(hi int) aiseat.Input {
		v := newView([]protocol.PlayerView{newSeat(0, withLibrary(shock, bear, dragon)), newSeat(1)},
			withBattlefield(sixLands()...),
			withChoice(libraryChoice("dig", "Dig Through Time — put two of them into your hand", hi, hi, shock, bear, dragon)))
		return input(0, v)
	}
	order := heuristic.New().SearchOrder(look(2))
	if order == nil {
		t.Fatal("no order for the bot's own two-card look")
	}
	score := func(id string) float64 { return order(legal.TargetCandidate{ID: uuid.MustParse(id)}) }
	if score(cardID(1)) <= score(cardID(2)) {
		t.Errorf("Dragon %.2f, Bear %.2f: want the Dragon first", score(cardID(1)), score(cardID(2)))
	}
	if heuristic.New().SearchOrder(look(1)) != nil {
		t.Error("a look that takes one card got an order")
	}
	if withConfig(func(c *heuristic.Config) { c.LookOrderByPick = false }).SearchOrder(look(2)) != nil {
		t.Error("with LookOrderByPick off the look keeps its reveal order (nil)")
	}
	// The same pick over the hand.
	v := newView([]protocol.PlayerView{newSeat(0, withHand(shock, bear, dragon)), newSeat(1)},
		withBattlefield(sixLands()...),
		withChoice(libraryChoice("pick", "choose two cards in your hand", 2, 2, shock, bear, dragon)))
	if heuristic.New().SearchOrder(input(0, v)) != nil {
		t.Error("a pick over the hand got a look order")
	}
}
