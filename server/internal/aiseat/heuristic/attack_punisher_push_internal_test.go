package heuristic

import (
	"strings"
	"testing"
)

// TestPunisherPushCutBeforeTheFirstAttacker is #10353's window (look46,
// seed 46460201, round 8, seq 1321): mono-green stompy on 10, fourteen
// creatures, a seat on 28 with three blockers, and heuristic3's Aurelia,
// the Law Above, whose five-attacker trigger puts the bot in reach of her
// swing. The kill needs a fifth attacker, which the gate keeps home, so
// under the switch no attacker goes "all-in for the kill". Off, the first
// of the four goes at the push's price, as in the audit.
func TestPunisherPushCutBeforeTheFirstAttacker(t *testing.T) {
	in := loadWindow(t, "10353-aurelia-push-cut")
	d, err := NewWithConfig(DefaultConfig()).Decide(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(d.Reason, "attack: all-in for the kill") {
		t.Errorf("chose %q (%s), want no all-in push the gate would cut", in.Moves[d.Index].Label, d.Reason)
	}
	off := DefaultConfig()
	off.PunisherPushCut = false
	d, err = NewWithConfig(off).Decide(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(d.Reason, "attack: all-in for the kill") {
		t.Errorf("switch off: chose %q (%s), want the all-in push as before", in.Moves[d.Index].Label, d.Reason)
	}
}

// TestPunisherPushCutOutOfReach: on 30 the firing leaves the bot on 27,
// out of Aurelia's swing, and the push goes.
func TestPunisherPushCutOutOfReach(t *testing.T) {
	in := loadWindow(t, "10353-aurelia-push-cut")
	for i := range in.View.Seats {
		if s := &in.View.Seats[i]; s.ID == in.Seat.String() {
			s.Life = 30
		}
	}
	d, err := NewWithConfig(DefaultConfig()).Decide(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(d.Reason, "attack: all-in for the kill") {
		t.Errorf("chose %q (%s), want the push out of reach", in.Moves[d.Index].Label, d.Reason)
	}
}
