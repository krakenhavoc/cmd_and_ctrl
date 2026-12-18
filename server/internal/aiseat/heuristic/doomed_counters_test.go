package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_counters_test.go is #6682: a Walking Ballista an opponent's
// removal is about to kill fires its counters first.

// doomedBallista is seat 0's Ballista with n counters, an opponent's
// Murder at it on the stack when doomed, in seat 1's main phase, and the
// moves: pass, a ping at seat 1 (40 life) and a ping at seat 1's 2/2.
func doomedBallista(t *testing.T, n int, doomed bool) aiseat.Input {
	t.Helper()
	b := ballista(cardID(1), n)
	bear := creature(cardID(5), 1, "Bear", 2, 2)
	opts := []viewOpt{withBattlefield(append(swamps(3, 40), b, bear)...), withTurn(7, 1, "precombat_main")}
	if doomed {
		murder, item := removal(1, cardID(9), cardID(1))
		opts = append(opts, withStack(murder), withStackItems(item))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40)), newSeat(2, withLife(40)), newSeat(3, withLife(40))}, opts...)
	v.Turn.PriorityHolder = 0
	face := pingMove(t, cardID(1), 1, 1, "Walking Ballista: ping heuristic1")
	face.Cost = counterCost(cardID(1), "+1/+1", 1)
	atBear := activateMove(t, 0, cardID(1), "Walking Ballista: ping Bear", counterCost(cardID(1), "+1/+1", 1))
	atBear.Params = mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 1,
		"targets": []map[string]string{{"kind": "card", "id": cardID(5)}}})
	return input(0, v, passMove(0), face, atBear)
}

func rankAll(cfg heuristic.Config, in aiseat.Input) map[int]float64 {
	out := map[int]float64{}
	for _, c := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		out[c.Index] = c.Value
	}
	return out
}

// The issue's windows: a 1/1 and a 3/3 Ballista under removal fire a
// counter (the bot is asked again after each, so all of them go).
func TestADoomedBallistaFiresItsCounters(t *testing.T) {
	for _, n := range []int{1, 3} {
		in := doomedBallista(t, n, true)
		d := decide(t, heuristic.New(), in)
		t.Logf("%d counters: %v, chose %q (%s)", n, rankAll(heuristic.DefaultConfig(), in), in.Moves[d.Index].Label, d.Reason)
		if d.Index == 0 {
			t.Errorf("%d counters under removal: the heuristic passed (%s), want a ping", n, d.Reason)
		}
	}
}

// With no removal at it, the Ballista keeps its counters; with the
// switch off, the doomed Ballista passes as before #6682.
func TestABallistaKeepsItsCountersUnlessDoomed(t *testing.T) {
	for _, n := range []int{1, 3} {
		in := doomedBallista(t, n, false)
		if d := decide(t, heuristic.New(), in); d.Index != 0 {
			t.Errorf("%d counters, nothing at it: chose %q (%s), want a pass", n, in.Moves[d.Index].Label, d.Reason)
		}
		cfg := heuristic.DefaultConfig()
		cfg.DoomedCounters = false
		in = doomedBallista(t, n, true)
		if d := decide(t, heuristic.NewWithConfig(cfg), in); d.Index != 0 {
			t.Errorf("%d counters, switch off: chose %q (%s), want the pass from before #6682", n, in.Moves[d.Index].Label, d.Reason)
		}
	}
}

var _ = legal.KindPass
