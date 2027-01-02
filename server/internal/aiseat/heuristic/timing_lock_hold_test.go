package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// timing_lock_hold_test.go is #10268's Config.TimingLockSkipsHolds: held
// instant removal lets go when an opponent's Teferi, Time Raveler
// (`shuts_opponents_instants`) is on the stack or the battlefield.

// teferiTR is Teferi, Time Raveler in seat controller's control; shuts
// sets the view's stamp.
func teferiTR(id string, controller int, shuts bool) protocol.CardView {
	c := spell(id, controller, "Teferi, Time Raveler", "{1}{W}{U}")
	c.TypeLine = "Legendary Planeswalker — Teferi"
	c.ShutsOpponentsInstants = shuts
	return c
}

func teferiOnBattlefield(controller int, shuts bool) func(*protocol.GameView) {
	return func(v *protocol.GameView) {
		v.Battlefield.Cards = append(v.Battlefield.Cards, teferiTR(cardID(31), controller, shuts))
	}
}

func TestTimingLockReleasesHeldRemoval(t *testing.T) {
	for _, tc := range []struct {
		name   string
		active int
		opts   []func(*protocol.GameView)
		hold   bool
	}{
		{"an opponent's Teferi on the stack", 1, []func(*protocol.GameView){withStack(teferiTR(cardID(30), 1, true))}, false},
		{"an opponent's Teferi in play, own main phase", 0, []func(*protocol.GameView){teferiOnBattlefield(1, true)}, false},
		{"a Teferi on the stack without the stamp", 1, []func(*protocol.GameView){withStack(teferiTR(cardID(30), 1, false))}, true},
		{"the bot's own Teferi in play", 0, []func(*protocol.GameView){teferiOnBattlefield(0, true)}, true},
		{"no Teferi, own main phase", 0, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := holdTable(t, tc.active, "precombat_main", tc.opts...)
			d := decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.hold {
				if got != "Pass priority" {
					t.Errorf("chose %q (%q), want the hold", got, d.Reason)
				}
				return
			}
			if got != label {
				t.Errorf("chose %q (%q), want %q: the window the hold waits for is shut", got, d.Reason, label)
			}
			off := heuristic.DefaultConfig()
			off.TimingLockSkipsHolds = false
			if d := decide(t, heuristic.NewWithConfig(off), in); chose(t, in, d) != "Pass priority" || !strings.HasPrefix(d.Reason, "hold") {
				t.Errorf("with TimingLockSkipsHolds off chose %q (%q), want the old hold: the test shows nothing", chose(t, in, d), d.Reason)
			}
		})
	}
}
