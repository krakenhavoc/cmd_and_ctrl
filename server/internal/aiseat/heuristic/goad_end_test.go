package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_end_test.go is #7535's Config.GoadEndNoThreat: Agitator Ant's
// "goad — the goad ends" trigger is not removal at the creatures it
// lists.

func goadEndsItem(id, target string) protocol.StackItemView {
	return protocol.StackItemView{
		ID: id, Kind: "triggered", Controller: seatID(1).String(), SourceCardID: cardID(8), Label: "goad — the goad ends",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: target}}, EndsOnlyExpiredGoads: true,
	}
}

// goadEndBallista is seat 0's Walking Ballista with n counters in seat
// 1's upkeep with items on the stack, over a pass and a ping at seat 1.
func goadEndBallista(t *testing.T, n int, stack []protocol.CardView, items ...protocol.StackItemView) aiseat.Input {
	t.Helper()
	ant := creature(cardID(8), 1, "Agitator Ant", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(36)), newSeat(2, withLife(40)), newSeat(3, withLife(40))},
		withBattlefield(append(swamps(3, 40), ballista(cardID(1), n), ant)...), withTurn(20, 1, "upkeep"),
		withStack(stack...), withStackItems(items...))
	v.Turn.PriorityHolder = 0
	face := pingMove(t, cardID(1), 1, 1, "Walking Ballista: ping heuristic1")
	face.Cost = counterCost(cardID(1), "+1/+1", 1)
	return input(0, v, passMove(0), face)
}

func noGoadEnd() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.GoadEndNoThreat = false
	return heuristic.NewWithConfig(c)
}

// Seeds 7585101 (three counters, down to the last) and 7585406 (two of
// the triggers on the stack): the Ballista keeps its counters. Off, it
// fires them.
func TestAGoadEndingIsNoThreatToTheBallista(t *testing.T) {
	for _, n := range []int{1, 3} {
		for _, items := range [][]protocol.StackItemView{
			{goadEndsItem("a", cardID(1))},
			{goadEndsItem("a", cardID(1)), goadEndsItem("b", cardID(1))},
		} {
			in := goadEndBallista(t, n, nil, items...)
			if d := decide(t, heuristic.New(), in); d.Index != 0 {
				t.Errorf("%d counters, %d triggers: chose %q (%s), want a pass", n, len(items), in.Moves[d.Index].Label, d.Reason)
			}
			if d := decide(t, noGoadEnd(), in); d.Index == 0 {
				t.Errorf("%d counters, %d triggers, switch off: passed (%s); the test no longer shows the difference", n, len(items), d.Reason)
			}
			if len(in.View.StackItems[0].Targets) != 1 {
				t.Fatal("the policy wrote to the caller's view")
			}
		}
	}
	if heuristic.BaselineConfig().GoadEndNoThreat {
		t.Error("BaselineConfig must read the trigger as before")
	}
}

// A removal spell at the Ballista still has it fire, alone or above the
// goad trigger, and so does another ability that does target it.
func TestARealThreatBesideAGoadEndingStillCounts(t *testing.T) {
	murder, item := removal(1, cardID(9), cardID(1))
	other := goadEndsItem("c", cardID(1))
	other.Label, other.EndsOnlyExpiredGoads = "Agitator Ant — destroy target creature", false
	for name, in := range map[string]aiseat.Input{
		"Murder":                    goadEndBallista(t, 1, []protocol.CardView{murder}, item),
		"Murder over the goad":      goadEndBallista(t, 1, []protocol.CardView{murder}, goadEndsItem("a", cardID(1)), item),
		"an ability that targets":   goadEndBallista(t, 1, nil, other),
		"the ability over the goad": goadEndBallista(t, 1, nil, goadEndsItem("a", cardID(1)), other),
	} {
		if d := decide(t, heuristic.New(), in); d.Index == 0 {
			t.Errorf("%s: passed (%s), want the counter fired", name, d.Reason)
		}
	}
}
