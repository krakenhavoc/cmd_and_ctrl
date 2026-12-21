package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wait_past_triggers_test.go pins #6719's Config.WaitPastTriggers: in
// the bot's own upkeep or draw step, a stack that holds only triggered
// abilities that target nothing leaves a response nothing to answer, so
// WaitForMain holds the cast as it does with an empty stack. Round 11's
// judged-aa4f5409-1047-s2 cast Assassin's Trophy in its own draw step in
// response to two opponents' "draw an additional card" triggers.

func TestACastWaitsPastUntargetedTriggers(t *testing.T) {
	windfall, cast := windfallFixture(t)
	spare := land(cardID(2), 0)
	draw := protocol.StackItemView{ID: "trig-draw", Kind: "triggered", Controller: seatID(1).String(), Owner: seatID(1).String(), SourceCardID: cardID(40), Label: "Dictate of Kruphix — draw an additional card"}
	targeted := draw
	targeted.ID, targeted.Label = "trig-target", "Deals 2 damage to any target"
	targeted.Targets = []protocol.TargetRefView{{Kind: "player", ID: seatID(0).String()}}
	activated := draw
	activated.ID, activated.Kind = "act", "activated"
	run := func(pol *heuristic.Policy, step string, items ...protocol.StackItemView) string {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(windfall, spare)), newSeat(1)},
			withBattlefield(manaLands(7, 0, 100)...), withTurn(9, 0, step), withStackItems(items...))
		in := input(0, v, passMove(0), cast(spare.InstanceID))
		return chose(t, in, decide(t, pol, in))
	}
	off := heuristic.DefaultConfig()
	off.WaitPastTriggers = false
	const castIt, pass = "Cast Unexpected Windfall", "Pass priority"
	for _, tc := range []struct {
		name    string
		step    string
		items   []protocol.StackItemView
		want    string
		wantOff string
	}{
		{"own draw step, an untargeted trigger", "draw", []protocol.StackItemView{draw}, pass, castIt},
		{"own upkeep, an untargeted trigger", "upkeep", []protocol.StackItemView{draw}, pass, castIt},
		{"own draw step, a trigger with a target", "draw", []protocol.StackItemView{draw, targeted}, castIt, castIt},
		{"own draw step, an activated ability", "draw", []protocol.StackItemView{activated}, castIt, castIt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := run(heuristic.New(), tc.step, tc.items...); !strings.HasPrefix(got, tc.want) {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
			if got := run(heuristic.NewWithConfig(off), tc.step, tc.items...); !strings.HasPrefix(got, tc.wantOff) {
				t.Errorf("with WaitPastTriggers off chose %q, want %q", got, tc.wantOff)
			}
		})
	}
	if heuristic.BaselineConfig().WaitPastTriggers {
		t.Error("BaselineConfig waits past triggers")
	}
}
