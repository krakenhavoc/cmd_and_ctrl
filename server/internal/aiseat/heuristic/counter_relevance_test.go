package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_relevance_test.go is #3615's Config.PriceCounterRelevance: a
// counter priced by what the spell it counters does to the bot.

func noCounterRelevance() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceCounterRelevance = false
	// #6657's price by the spell's threat would keep the counter on its
	// own; this test isolates the relevance rule.
	c.PriceCounterThreat = false
	return heuristic.NewWithConfig(c)
}

// counterTable is three seats: seat 1 Bolts the Bear of seat `victim`,
// and the bot (seat 0) holds Counterspell with two lands up. extra items
// go on the stack above the Bolt.
func counterTable(t *testing.T, victim int, extra ...protocol.CardView) (protocol.GameView, string, string) {
	t.Helper()
	counter := spell(cardID(1), 0, "Counterspell", "{U}{U}")
	counter.TypeLine = "Instant"
	bear := creature(cardID(2), victim, "Bear", 2, 2)
	c, it := bolt(1, cardID(30), bear.InstanceID, 3)
	stack := []protocol.CardView{c}
	items := []protocol.StackItemView{it}
	for _, e := range extra {
		stack = append(stack, e)
		items = append(items, protocol.StackItemView{
			ID: "item-" + e.InstanceID, Kind: "spell", Controller: e.Controller,
			SourceCardID: e.InstanceID, Targets: []protocol.TargetRefView{{Kind: "card", ID: c.InstanceID}},
		})
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(counter)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{bear}, manaLands(2, 0, 100)...)...),
		withStack(stack...), withStackItems(items...),
		withTurn(5, 1, "precombat_main"),
	)
	return v, counter.InstanceID, c.InstanceID
}

// The arena's case: one opponent's removal at another opponent's
// creature. Countering it spends a card to save an opponent's Bear, so
// the bot keeps its Counterspell. With the price off it counters.
func TestNoCounterForRemovalAtAnotherOpponent(t *testing.T) {
	v, counter, target := counterTable(t, 2)
	in := input(0, v, passMove(0), castMove(t, 0, counter, "Counter the Bolt", cardTarget(target)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep its Counterspell", got)
	}
	if got := chose(t, in, decide(t, noCounterRelevance(), in)); got == "Pass priority" {
		t.Errorf("with PriceCounterRelevance off the heuristic passed; the test no longer shows the difference")
	}
}

// The Bolt is at the bot's own Bear: the counter is worth what it was.
func TestCounterForRemovalAtTheBot(t *testing.T) {
	v, counter, target := counterTable(t, 0)
	in := input(0, v, passMove(0), castMove(t, 0, counter, "Counter the Bolt", cardTarget(target)))
	on := rankValue(t, heuristic.New(), in, "Counter the Bolt")
	cfg := heuristic.DefaultConfig()
	cfg.PriceCounterRelevance = false
	off := rankValue(t, heuristic.NewWithConfig(cfg), in, "Counter the Bolt")
	if !nearly(on, off) {
		t.Errorf("countering a Bolt at the bot's Bear priced %.3f, want the unchanged %.3f", on, off)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter the Bolt" {
		t.Errorf("the heuristic chose %q, want the counter", got)
	}
}

// Another seat's counter is already at the Bolt (here the Bolt is at
// the bot's Bear, so only the pending counter makes the difference):
// a second counter takes nothing.
func TestNoSecondCounterOnACounteredSpell(t *testing.T) {
	theirs := spell(cardID(40), 2, "Negate", "{1}{U}")
	theirs.TypeLine = "Instant"
	v, counter, target := counterTable(t, 0, theirs)
	in := input(0, v, passMove(0), castMove(t, 0, counter, "Counter the Bolt", cardTarget(target)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep its Counterspell", got)
	}
	if got := chose(t, in, decide(t, noCounterRelevance(), in)); got == "Pass priority" {
		t.Errorf("with PriceCounterRelevance off the heuristic passed; the test no longer shows the difference")
	}
}
