package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_passing_test.go — #6924: a sweep's loss of Alexios, held by the
// bot, is the opponent's who takes it at the next upkeep.

// E 13026 ns R9: holding a 12/10 Alexios, Lord Windgrace's +2 discarded
// Kindred Dominance, the one card that killed it, as a dead wipe. The
// cleanup discard now keeps the wipe and gives up the other spell; with
// the switch off it gives up the wipe.
func TestTheDiscardKeepsTheWipeThatKillsAlexios(t *testing.T) {
	in := alexiosDiscard(t)
	off := heuristic.DefaultConfig()
	off.SweepPassingControl = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "discard Kindred Dominance" {
		t.Fatalf("switch off chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "discard Withering Torment" {
		t.Errorf("holding Alexios, chose %q; want the wipe kept", got)
	}
}

// alexiosDiscard is the cleanup discard of E 13026 ns: the bot holds a
// 12/10 Alexios, Kindred Dominance and Withering Torment.
func alexiosDiscard(t *testing.T) aiseat.Input {
	t.Helper()
	wipe := sorcery(cardID(1), 0, "Kindred Dominance", "{5}{B}{B}", nil)
	wipe.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy", Partial: true}}
	torment := spell(cardID(2), 0, "Withering Torment", "{2}{B}")
	cards := []protocol.CardView{wipe, torment}
	alexios := creature(cardID(10), 0, "Alexios, Deimos of Kosmos", 12, 10, keywords("trample"))
	alexios.Owner = seatID(2).String()
	alexios.Purpose = &protocol.PurposeView{ControlPassesEachUpkeep: true}
	bf := []protocol.CardView{alexios, creature(cardID(11), 1, "Beast", 3, 3)}
	for i := 0; i < 7; i++ {
		bf = append(bf, manaLand(cardID(20+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(cards...)), newSeat(1), newSeat(2)},
		withBattlefield(bf...), withTurn(26, 0, "cleanup"))
	in := input(0, v)
	for i := range cards {
		in.Moves = append(in.Moves, discardMove(t, 0, "discard "+cards[i].Name, cards[i].InstanceID))
	}
	return in
}
