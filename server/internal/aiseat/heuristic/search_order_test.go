package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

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
