package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wait_past_goad_ends_test.go pins #8147's Config.WaitPastGoadEnds: the
// legacy "goad — the goad ends" trigger lists the creatures it names as
// Targets, but it targets nothing and does nothing (#7535), so in the
// bot's own upkeep it leaves WaitPastTriggers' window open, as an
// untargeted trigger does. judged75's judged-6071f30e-1552-s0 paid {3}
// for Laser Screwdriver's goad above two of them.

func TestACastWaitsPastTheGoadEnds(t *testing.T) {
	windfall, cast := windfallFixture(t)
	spare := land(cardID(2), 0)
	goadEnds := protocol.StackItemView{ID: "trig-goad", Kind: "triggered", Controller: seatID(0).String(), Owner: seatID(0).String(),
		SourceCardID: cardID(41), Label: "goad — the goad ends",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(42)}}}
	damage := goadEnds
	damage.ID, damage.Label = "trig-damage", "Deals 2 damage to any target"
	run := func(pol *heuristic.Policy, items ...protocol.StackItemView) string {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(windfall, spare)), newSeat(1)},
			withBattlefield(manaLands(7, 0, 100)...), withTurn(9, 0, "upkeep"), withStackItems(items...))
		in := input(0, v, passMove(0), cast(spare.InstanceID))
		return chose(t, in, decide(t, pol, in))
	}
	off := heuristic.DefaultConfig()
	off.WaitPastGoadEnds = false
	const castIt, pass = "Cast Unexpected Windfall", "Pass priority"
	for _, tc := range []struct {
		name    string
		items   []protocol.StackItemView
		want    string
		wantOff string
	}{
		{"own upkeep, the goad ends", []protocol.StackItemView{goadEnds}, pass, castIt},
		{"own upkeep, the goad ends beside a targeted trigger", []protocol.StackItemView{goadEnds, damage}, castIt, castIt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := run(heuristic.New(), tc.items...); !strings.HasPrefix(got, tc.want) {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
			if got := run(heuristic.NewWithConfig(off), tc.items...); !strings.HasPrefix(got, tc.wantOff) {
				t.Errorf("with WaitPastGoadEnds off chose %q, want %q", got, tc.wantOff)
			}
		})
	}
	if heuristic.BaselineConfig().WaitPastGoadEnds {
		t.Error("BaselineConfig waits past the goad ends")
	}
}
