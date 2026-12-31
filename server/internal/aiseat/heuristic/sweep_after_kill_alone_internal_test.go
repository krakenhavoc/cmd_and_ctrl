package heuristic

import (
	"strings"
	"testing"
)

// sweep_after_kill_alone_internal_test.go answers #10337's question for
// the heuristic lane: with SwingBeforeSweep (#8117) on, does
// SweepAfterKill (#6724) still decide anything? It does. SwingBeforeSweep
// waits only for a sweep that removes every creature of the bot's that can
// attack, at full mana cost, for at least sweepSwingSure sure damage.
// SweepAfterKill waits whenever the swing kills a seat and the sweep would
// stop it. In 40 four-seat games on the five curated and wide tables
// (seeds 38710100–38710507, R214 bot387), 8 sweeps were held for the
// swing: 5 by SwingBeforeSweep alone and 3 by SweepAfterKill alone, none
// by both. These are the 3. With SweepAfterKill off, each is cast in the
// first main phase, before the swing that kills a seat.

func TestSweepAfterKillAloneHoldsTheSweep(t *testing.T) {
	for _, tc := range []struct {
		window, sweep string
	}{
		// Blasphemous Act costs {1} less per creature on the board, so
		// SwingBeforeSweep leaves it alone.
		{"10337-blasphemous-act-after-kill", "Blasphemous Act"},
		// The swing kills heuristic2 on 10, past blockers, so its
		// damage is not sure.
		{"10337-damnation-after-kill", "Damnation"},
		// Kindred Dominance spares the creature type the bot names.
		{"10337-kindred-dominance-after-kill", "Kindred Dominance"},
	} {
		t.Run(tc.sweep, func(t *testing.T) {
			in := loadWindow(t, tc.window)
			d, err := NewWithConfig(DefaultConfig()).Decide(t.Context(), in)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(d.Reason, tc.sweep+" waits for the second main phase") {
				t.Errorf("chose %q (%s), want %s held for the swing", in.Moves[d.Index].Label, d.Reason, tc.sweep)
			}
			off := DefaultConfig()
			off.SweepAfterKill = false
			if got := decideLabel(t, off, in); !strings.HasPrefix(got, "Cast "+tc.sweep) {
				t.Errorf("SweepAfterKill off: chose %q, want %s cast now (SwingBeforeSweep does not hold it)", got, tc.sweep)
			}
		})
	}
}
