package heuristic_test

import (
	"sort"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6592, izzet-spellslinger at ten lands (seed 9300's table, game
// a5b607a4, seq 2491): a hand of ten, three to discard. The enumerator's
// twelve subsets were spent in hand order and every one held Aetherize
// and Counterspell, so the bot threw both away and kept an Island. The
// discard price orders the hand cheapest-to-keep first: the three cards
// the enumerator then offers first are lands, and that subset outscores
// the one the bot chose.
func izzetDiscardWindow() (protocol.GameView, []protocol.CardView) {
	hand := []protocol.CardView{
		spell(cardID(1), 0, "Aetherize", "{3}{U}"),
		spell(cardID(2), 0, "Counterspell", "{U}{U}"),
		spell(cardID(3), 0, "Big Score", "{3}{R}"),
		creature(cardID(4), 0, "Guttersnipe", 2, 2, func(c *protocol.CardView) { c.ManaCost = "{2}{R}" }),
		manaLand(cardID(5), 0, "Mountain", "Basic Land — Mountain", "{R}"),
		manaLand(cardID(6), 0, "Island", "Basic Land — Island", "{U}"),
		manaLand(cardID(7), 0, "Island", "Basic Land — Island", "{U}"),
		manaLand(cardID(8), 0, "Island", "Basic Land — Island", "{U}"),
		spell(cardID(9), 0, "Swan Song", "{U}"),
		manaLand(cardID(10), 0, "Exotic Orchard", "Land", "{U}"),
	}
	var bf []protocol.CardView
	for i := 0; i < 5; i++ {
		bf = append(bf, manaLand(cardID(20+i), 0, "Island", "Basic Land — Island", "{U}"))
		bf = append(bf, manaLand(cardID(30+i), 0, "Mountain", "Basic Land — Mountain", "{R}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(14, 0, "cleanup"))
	return v, hand
}

func TestTheDiscardPriceOffersThreeLandsFirstAtTenLands(t *testing.T) {
	v, hand := izzetDiscardWindow()
	order := heuristic.New().DiscardPrice(input(0, v))
	if order == nil {
		t.Fatal("DiscardPrice is nil with DefaultConfig: the hand would be offered in hand order")
	}
	byName := map[string]string{}
	ids := make([]string, len(hand))
	for i := range hand {
		ids[i] = hand[i].InstanceID
		byName[hand[i].InstanceID] = hand[i].Name
	}
	price := func(id string) float64 {
		return order(legal.TargetCandidate{ID: uuid.MustParse(id)})
	}
	sort.SliceStable(ids, func(i, j int) bool { return price(ids[i]) < price(ids[j]) })
	for _, id := range ids[:3] {
		if !isLandName(byName[id]) {
			t.Errorf("cheapest three = %s, %s, %s; want three lands at ten lands in play",
				byName[ids[0]], byName[ids[1]], byName[ids[2]])
			break
		}
	}

	// The subset that comes first now outscores the one the bot took.
	in := input(0, v,
		discardMove(t, 0, "Aetherize, Counterspell, Mountain", cardID(1), cardID(2), cardID(5)),
		discardMove(t, 0, "the three cheapest", ids[0], ids[1], ids[2]),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "the three cheapest" {
		t.Errorf("chose %q, want the three cheapest cards", got)
	}

	off := heuristic.DefaultConfig()
	off.OrderDiscards = false
	if heuristic.NewWithConfig(off).DiscardPrice(input(0, v)) != nil {
		t.Error("OrderDiscards off must keep the hand order (a nil DiscardPrice)")
	}
}

func isLandName(n string) bool {
	switch n {
	case "Mountain", "Island", "Exotic Orchard":
		return true
	}
	return false
}
