package heuristic

import (
	"math"
	"slices"
	"testing"
)

// one_draw_swing_memo_internal_test.go pins oneDrawLethalFloor's kept
// swing (data159, one_draw_swing_memo.go): the same floors as working
// it out afresh, a memory that starts over when the board changes under
// the state, and a copy of the state that never reads its owner's.

func TestOneDrawSwingMemoKeepsTheFloors(t *testing.T) {
	cfg := DefaultConfig()
	p := NewWithConfig(cfg)
	beast := odlCreature("beast", seatB, 4, 4)
	bear := odlCreature("bear", seatB, 3, 3)
	red := odlSeat{hand: odlUnseen(5), handCount: 5, libCount: 60, commander: odlCommander(seatB, "R")}
	st := odlBoard(t, p, 10, red, beast, bear)
	floor := (1 - math.Pow(1-oneDrawReachRG, 6)) / cfg.OneDrawLethalShare * cfg.LethalClockFloor
	for range 2 {
		for _, id := range []string{"beast", "bear"} {
			if got := st.oneDrawLethalFloor(cfg, st.bf[id]); math.Abs(got-floor) > 1e-9 {
				t.Errorf("%s: floor %.4f, want %.4f", id, got, floor)
			}
		}
	}
	if st.oneDrawSwings == nil || len(st.oneDrawSwings.seats) != 1 {
		t.Fatalf("the swing is not kept per seat: %+v", st.oneDrawSwings)
	}
	if got := st.oneDrawSwings.seats[seatB.String()]; got != [2]int{7, 2} {
		t.Errorf("kept swing %v, want [7 2] (4 + 3 from two attackers)", got)
	}

	// The bot's 5/5 comes home in place: the 4/4 is blocked, the swing
	// is 3, and neither creature is worth a floor any more.
	st.view.Battlefield.Cards = append(slices.Clone(st.view.Battlefield.Cards), odlCreature("wall", seatA, 5, 5))
	for _, id := range []string{"beast", "bear"} {
		if got := st.oneDrawLethalFloor(cfg, st.bf[id]); got != 0 {
			t.Errorf("after the board changed, %s: floor %.2f, want 0", id, got)
		}
	}

	// A copy of the state with its own board reads its own swing, and
	// leaves its owner's alone.
	fresh := odlBoard(t, p, 10, red, beast, bear)
	_ = fresh.oneDrawLethalFloor(cfg, fresh.bf["beast"])
	next := *fresh
	v := *fresh.view
	v.Battlefield.Cards = append(slices.Clone(v.Battlefield.Cards), odlCreature("wall", seatA, 5, 5))
	next.view = &v
	if got := next.oneDrawLethalFloor(cfg, next.bf["beast"]); got != 0 {
		t.Errorf("the copy with a blocker home: floor %.2f, want 0", got)
	}
	if got := fresh.oneDrawLethalFloor(cfg, fresh.bf["beast"]); math.Abs(got-floor) > 1e-9 {
		t.Errorf("the owner after its copy: floor %.4f, want %.4f", got, floor)
	}
}
