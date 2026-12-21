package heuristic

import "testing"

// TestTeamCounterLabel pins #7120's read of a row's label: Mikaeus, the
// Lunarch's row reaches each OTHER creature, Leyline-style text each one,
// and a counter on the source alone is neither.
func TestTeamCounterLabel(t *testing.T) {
	for _, tc := range []struct {
		label  string
		n      int
		others bool
	}{
		{"{T}, Remove a +1/+1 counter from Mikaeus: Put a +1/+1 counter on each other creature you control.", 1, true},
		{"{6}{G}{G}: Put a +1/+1 counter on each creature you control.", 1, false},
		{"{T}: Put a +1/+1 counter on Mikaeus.", 0, false},
	} {
		if n, others := teamCounterLabel(tc.label); n != tc.n || others != tc.others {
			t.Errorf("teamCounterLabel(%q) = %d, %v; want %d, %v", tc.label, n, others, tc.n, tc.others)
		}
	}
}

// TestThreatenLabel pins #7118's read of a threaten trigger.
func TestThreatenLabel(t *testing.T) {
	if !threatenLabel("gain control of target creature until end of turn") {
		t.Error("Coercive Recruiter's label is a threaten")
	}
	if threatenLabel("gain control of target creature") {
		t.Error("a permanent steal is not a threaten")
	}
}
