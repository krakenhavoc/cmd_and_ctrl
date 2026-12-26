package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// salvage_answer_test.go is Config.SalvageYieldsToOwnAnswer (#3615
// data31, #7324, salvage_answer.go): Pongify does not salvage the bot's
// own commander from a removal spell the bot can counter.

// CounterSavesCommander (#8568) is off too: it prices the counter at
// the commander's tax, which by itself also beats the salvage, and this
// test is about SalvageYieldsToOwnAnswer.
func salvageOverAnswer() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) {
		c.SalvageYieldsToOwnAnswer = false
		c.CounterSavesCommander = false
	})
}

// trophyTable is data31's wide 53101 B, turn 4, combat damage step:
// seat 2's Assassin's Trophy aimed at the bot's commander Yuriko, the
// Tiger's Shadow, the bot holding Pongify and, with counter true,
// Counterspell, on three Islands.
func trophyTable(t *testing.T, counter bool) aiseat.Input {
	return trophyTableAt(t, counter, true)
}

// trophyTableAt is trophyTable with Yuriko a commander or, with cmdr
// false, an ordinary creature.
func trophyTableAt(t *testing.T, counter, cmdr bool) aiseat.Input {
	t.Helper()
	var opts []cardOpt
	if cmdr {
		opts = append(opts, commander())
	}
	yuriko := creature(cardID(40), 0, "Yuriko, the Tiger's Shadow", 1, 3, opts...)
	yuriko.ManaCost = "{1}{U}{B}"
	trophy := spell(cardID(30), 2, "Assassin's Trophy", "{B}{G}")
	trophy.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	item := protocol.StackItemView{ID: trophy.InstanceID, Kind: "spell", Controller: trophy.Controller, SourceCardID: trophy.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: yuriko.InstanceID}}}
	ape := pongify(cardID(2))
	hand := []protocol.CardView{ape}
	moves := []legal.Move{passMove(0), castMove(t, 0, ape.InstanceID, "Pongify Yuriko", cardTarget(yuriko.InstanceID))}
	if counter {
		cs := spell(cardID(3), 0, "Counterspell", "{U}{U}")
		hand = append(hand, cs)
		moves = append(moves, castMove(t, 0, cs.InstanceID, "Counter the Trophy", cardTarget(trophy.InstanceID)))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(36), withHand(hand...)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{yuriko}, manaLands(3, 0, 100)...)...),
		withStack(trophy), withStackItems(item),
		withTurn(4, 2, "combat_damage"),
	)
	return input(0, v, moves...)
}

// The bot can counter the Trophy, so Yuriko is not lost: the counter,
// not Pongify at its own commander. With the switch off it salvaged.
func TestSalvageYieldsToTheBotsOwnCounter(t *testing.T) {
	in := trophyTable(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter the Trophy" {
		t.Fatalf("Assassin's Trophy at Yuriko with Counterspell in hand: the heuristic chose %q, want the counter", got)
	}
	if got := chose(t, in, decide(t, salvageOverAnswer(), in)); got != "Pongify Yuriko" {
		t.Errorf("with SalvageYieldsToOwnAnswer off it chose %q, want the salvage that was the miss", got)
	}
}

// Without a counter the Trophy takes Yuriko either way, and #7206's
// salvage stands.
func TestSalvageStandsWithoutACounter(t *testing.T) {
	in := trophyTable(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pongify Yuriko" {
		t.Errorf("no counter in hand: the heuristic chose %q, want Pongify's salvage", got)
	}
}

// An ordinary creature keeps #7206's comparison of the two prices: the
// salvage's token against the counter's price (311012's Swan Song and
// Prosperous Thief). Here Pongify's 3/3 outprices Counterspell's save of
// a 1/3.
func TestSalvageOfANonCommanderStillWeighsTheCounter(t *testing.T) {
	in := trophyTableAt(t, true, false)
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, salvageOverAnswer(), in))
	if on != off {
		t.Errorf("a non-commander under the Trophy: the heuristic chose %q with the switch on and %q with it off, want the same", on, off)
	}
}
