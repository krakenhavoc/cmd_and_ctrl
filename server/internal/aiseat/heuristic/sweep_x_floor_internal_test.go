package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestMartialCoupBelowItsFloorIsNoWipe is #8025's window, seed 7878302
// round 8 (fake-wipe-ac51a1b6-1348-s0): at 8 life with five lands the
// bot cast Martial Coup for X=3 as "cast wipe (+7.91)" over Prosperous
// Bandit. At X=3 the card makes three Soldiers and destroys nothing.
func TestMartialCoupBelowItsFloorIsNoWipe(t *testing.T) {
	in := loadStrengthInput(t, "fake-wipe-ac51a1b6-1348-s0")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	const coup = "Cast Martial Coup for X=3"
	if got := pick(DefaultConfig()); got == coup || !strings.HasPrefix(got, "Cast ") {
		t.Errorf("chose %q, want a creature cast", got)
	}
	off := DefaultConfig()
	off.SweepXFloor = false
	// #8116: with the last opponent counted once, three Soldiers no
	// longer outbid Prosperous Bandit even without the floor, so the
	// window is shown at the old heads-up weight.
	off.CountLastOpponentOnce = false
	if got := pick(off); got != coup {
		t.Errorf("SweepXFloor off chose %q; the window no longer shows the difference (want %q)", got, coup)
	}
}

// TestSweepXFloorTakesNothingBelowAndAllAtIt pins sweepShare on a
// declared floor: nothing below it, the whole creature at it, and the
// off path's partial share at every X.
func TestSweepXFloorTakesNothingBelowAndAllAtIt(t *testing.T) {
	st := &state{me: "me", evals: map[string]*SeatEval{"me": {}, "a": {}}}
	opp := &protocol.CardView{InstanceID: "m", Name: "Mirko, Obsessive Theorist", Controller: "a",
		TypeLine: "Legendary Creature — Vampire Rogue", Power: 7, Toughness: 9}
	sw := protocol.SweepView{Matches: "creatures", How: "destroy", MinX: 5}
	if got := st.sweepShare(opp, &sw, 3); got != 0 {
		t.Errorf("X=3 takes %v of Mirko, want 0", got)
	}
	if got := st.sweepShare(opp, &sw, 5); got != 1 {
		t.Errorf("X=5 takes %v of Mirko, want 1", got)
	}
	legacy := legacyXFloorSweeps([]protocol.SweepView{sw})
	if got := st.sweepShare(opp, &legacy[0], 3); got != partialShare {
		t.Errorf("the off path takes %v of Mirko at X=3, want %v", got, partialShare)
	}
}
