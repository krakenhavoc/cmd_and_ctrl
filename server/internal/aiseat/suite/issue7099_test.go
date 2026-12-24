package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// issue7099_test.go pins the two boards derived from #7099's last judged
// windows, with today's catalog declarations: each passes, and the judged
// original, the same board without them, still misses.
func TestDamageThatKillsNothingIsNotRemoval(t *testing.T) {
	for _, tc := range []struct{ declared, frozen string }{
		{"bite-3c6fa757-763-s1", "judged-3c6fa757-763-s1"},
		{"ping-3b5d134f-1664-s1", "judged-3b5d134f-1664-s1"},
	} {
		if r := Run(context.Background(), loadIDs(t, tc.declared), heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: chose %q", tc.declared, r.Label)
		}
		if r := Run(context.Background(), loadIDs(t, tc.frozen), heuristic.New(), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s: chose %q without the declarations; the test no longer shows the difference", tc.frozen, r.Label)
		}
	}
}
