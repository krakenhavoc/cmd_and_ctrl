package heuristic

import "testing"

// TestNoAttackerSaveForAnAttackerTheStackRemoves is #10407's window
// (Two-Headed Giant, seed 19820302, turn 11, round 6, decision seq 592):
// Aurelia, the Law Above attacks the team on 11 with 11 power, and the
// teammate's Reality Shift at her is on the stack. Go for the Throat at
// her stops no damage the stack doesn't already stop, so it gets no
// lethal-save credit and the bot passes. With PriceStackDoom off it is
// cast at her as before (+45.02, the credit and her body).
func TestNoAttackerSaveForAnAttackerTheStackRemoves(t *testing.T) {
	in := loadWindow(t, "data198-throat-under-reality-shift")
	const throat = "Cast Go for the Throat targeting Aurelia, the Law Above"
	if got := decideLabel(t, DefaultConfig(), in); got == throat {
		t.Errorf("chose %q over the teammate's Reality Shift at her, want no second removal", got)
	}
	off := DefaultConfig()
	off.PriceStackDoom = false
	if got := decideLabel(t, off, in); got != throat {
		t.Errorf("PriceStackDoom off: chose %q, want %q as before", got, throat)
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	if gone := p.stackRemovedAttackers(st); len(gone) != 1 {
		t.Errorf("stack-removed attackers = %v, want Aurelia alone", gone)
	}
}
