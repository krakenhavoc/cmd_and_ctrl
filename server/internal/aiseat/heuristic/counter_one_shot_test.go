package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_one_shot_test.go is #8495's Config.CounterOneShotByEffect: a
// permanent spell whose only rows sacrifice it is priced as a counter
// target by its effect, not its body.

// baubleTable is the table's leader (seat 1, three 3/3 fliers) casting
// a Wayfarer's Bauble, the bot holding two counters that can answer it
// (countersAt 2, which halves the keep bar, as the Offer did in the game). rows are the
// Bauble's ability rows.
func baubleTable(t *testing.T, rows ...protocol.AbilityRowView) aiseat.Input {
	t.Helper()
	bauble := spell(cardID(30), 1, "Wayfarer's Bauble", "{1}")
	bauble.TypeLine = "Artifact"
	bauble.AbilityRows = rows
	counter := spell(cardID(1), 0, "Counterspell", "{U}{U}")
	other := spell(cardID(2), 0, "Negate", "{1}{U}")
	item := protocol.StackItemView{ID: "item-bauble", Kind: "spell", Controller: bauble.Controller, SourceCardID: bauble.InstanceID}
	board := append(manaLands(3, 0, 100), manaLands(4, 1, 200)...)
	board = append(board,
		creature(cardID(40), 1, "Thopter", 3, 3, keywords("flying")),
		creature(cardID(41), 1, "Thopter", 3, 3, keywords("flying")),
		creature(cardID(42), 1, "Thopter", 3, 3, keywords("flying")))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(counter, other)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(board...),
		withStack(bauble), withStackItems(item),
		withTurn(5, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, counter.InstanceID, "Counter it", cardTarget(bauble.InstanceID)),
		castMove(t, 0, other.InstanceID, "Negate it", cardTarget(bauble.InstanceID)))
}

func baubleRow(sacrificeSelf bool) protocol.AbilityRowView {
	return protocol.AbilityRowView{
		Kind: "activated", Label: "{2}, {T}, Sacrifice Wayfarer's Bauble: Search for a basic land",
		Purpose: &protocol.PurposeView{Lands: 1, Answers: &[]string{"value"}}, SacrificeSelf: sacrificeSelf,
	}
}

// Seed 1770000 turn 5 (#8495): a counter is not spent on a one-shot
// Bauble; with the switch off it is, as it was in the game.
func TestCounterKeptOffAOneShotPermanent(t *testing.T) {
	in := baubleTable(t, baubleRow(true))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q at a Wayfarer's Bauble, want to keep the counter", got)
	}
	off := heuristic.DefaultConfig()
	off.CounterOneShotByEffect = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == "Pass priority" {
		t.Errorf("with CounterOneShotByEffect off the heuristic passed; the test no longer shows the difference")
	}
}

// A permanent with a row that does not sacrifice it keeps its body: the
// same artifact whose row costs only {2} and a tap is priced as before.
func TestCounterPricesARepeatableRowByItsBody(t *testing.T) {
	in := baubleTable(t, baubleRow(false))
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := heuristic.DefaultConfig()
	off.CounterOneShotByEffect = false
	if was := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); on != was {
		t.Errorf("a repeatable row: the heuristic chose %q, %q with the switch off; want the same", on, was)
	}
	if on == "Pass priority" {
		t.Errorf("a repeatable row: the heuristic passed; want the body priced as before (the counter)")
	}
}
