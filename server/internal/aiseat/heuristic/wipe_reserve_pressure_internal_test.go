package heuristic

import "testing"

// wipe_reserve_pressure_internal_test.go, #8130: judged74's Deadly Tempest
// window, and #6658's turn-3 Day of Judgment, under each switch.

func TestWipeReserveShrinksUnderPressure(t *testing.T) {
	in := loadStrengthInput(t, "judged-8e410fd4-1052-s1")
	off := DefaultConfig()
	off.WipeReserveUnderPressure = false
	if got := decideLabel(t, DefaultConfig(), in); got != "Cast Deadly Tempest" {
		t.Errorf("chose %q, want Deadly Tempest on the 14 power in front of 16 life", got)
	}
	if got := decideLabel(t, off, in); got != "Cast Necromancy" {
		t.Errorf("switch off: chose %q, want Necromancy as in the game", got)
	}
	p := &Policy{cfg: DefaultConfig()}
	st := p.newState(in)
	for _, m := range in.Moves {
		if m.Label != "Cast Deadly Tempest" {
			continue
		}
		cp := decode[castParams](m.Params)
		ps := castPurpose(st.castSource(cp.InstanceID), cp)
		// 14 power at 16 life: 2·(1 − 14/16) = 0.25.
		if got := st.wipeReserveShare(p.cfg, ps.sweeps, 0, nil); got != 0.25 {
			t.Errorf("share = %v, want 0.25", got)
		}
		if got := st.wipeReserveShare(off, ps.sweeps, 0, nil); got != 1 {
			t.Errorf("switch off: share = %v, want 1", got)
		}
	}
}

// A turn-3 Day of Judgment on a 1/1 and a 3/2 at 40 life keeps the whole
// reserve, and the bot still waits.
func TestWipeReserveWholeOnASmallBoard(t *testing.T) {
	in := loadStrengthInput(t, "judged-d33b07ff-591-s1")
	if got := decideLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("chose %q, want to keep Day of Judgment", got)
	}
	p := &Policy{cfg: DefaultConfig()}
	st := p.newState(in)
	for _, m := range in.Moves {
		if m.Label != "Cast Day of Judgment" {
			continue
		}
		cp := decode[castParams](m.Params)
		ps := castPurpose(st.castSource(cp.InstanceID), cp)
		if got := st.wipeReserveShare(p.cfg, ps.sweeps, 0, nil); got != 1 {
			t.Errorf("share = %v, want 1 for 4 power at 40 life", got)
		}
	}
}
