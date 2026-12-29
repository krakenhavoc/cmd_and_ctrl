package main

import "testing"

// TestDecisionLogMaxBytes pins --decision-log-max-mib (data159): 0 keeps
// decisionlog's default, a negative value lifts the cap, and N is N MiB.
func TestDecisionLogMaxBytes(t *testing.T) {
	for _, c := range []struct{ mib, want int64 }{{0, 0}, {-1, -1}, {-7, -1}, {1, 1 << 20}, {512, 512 << 20}} {
		if got := decisionLogMaxBytes(c.mib); got != c.want {
			t.Errorf("decisionLogMaxBytes(%d) = %d, want %d", c.mib, got, c.want)
		}
	}
}
