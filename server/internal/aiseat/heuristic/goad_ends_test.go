package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_ends_test.go is #7535's Config.GoadEndsNoThreat: an opponent's
// legacy "goad — the goad ends" trigger listing the bot's Walking
// Ballista is no removal at it.

// goadEndsBallista is doomedBallista's board and moves with, in place of
// Murder, seat 1's Agitator Ant's trigger labelled label listing the
// Ballista (judged48, seed 7585101, seqs 749–751), in seat 1's upkeep.
func goadEndsBallista(t *testing.T, n int, label string) aiseat.Input {
	t.Helper()
	moves := doomedBallista(t, n, false).Moves
	ant := creature(cardID(6), 1, "Agitator Ant", 2, 2)
	item := protocol.StackItemView{
		ID: "goad-ends", Kind: "triggered", Controller: seatID(1).String(), SourceCardID: ant.InstanceID,
		Label: label, Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(1)}},
	}
	bear := creature(cardID(5), 1, "Bear", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40)), newSeat(2, withLife(40)), newSeat(3, withLife(40))},
		withBattlefield(append(swamps(3, 40), ballista(cardID(1), n), bear, ant)...), withStackItems(item), withTurn(7, 1, "upkeep"))
	v.Turn.PriorityHolder = 0
	return input(0, v, moves...)
}

func TestTheGoadEndsIsNoRemovalAtTheBallista(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.GoadEndsNoThreat = false
	for _, tc := range []struct {
		name  string
		label string
		pol   *heuristic.Policy
		pass  bool
	}{
		{"the goad ends", "goad — the goad ends", heuristic.New(), true},
		{"a card's own label", "Alela, Cunning Conqueror — the goad ends", heuristic.New(), true},
		{"switch off", "goad — the goad ends", heuristic.NewWithConfig(off), false},
		{"any other trigger at it", "Agitator Ant — deal 1 damage to target creature", heuristic.New(), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, n := range []int{1, 2} {
				in := goadEndsBallista(t, n, tc.label)
				d := decide(t, tc.pol, in)
				if got := d.Index == 0; got != tc.pass {
					t.Errorf("%d counters: chose %q (%s), want pass=%v", n, in.Moves[d.Index].Label, d.Reason, tc.pass)
				}
			}
		})
	}
	if heuristic.BaselineConfig().GoadEndsNoThreat {
		t.Fatal("baseline must read the goad-ends trigger as before #7535")
	}
}
