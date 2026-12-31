package heuristic

import (
	"strings"
	"testing"
)

// removal_over_line_sweep_internal_test.go is #10404: removalOverLine
// (#10212) does not cast a sweep the sweep hold (#9818) keeps. Seed
// 505000100, round 12, seq 2202: esper-control, in its own precombat main
// on 38 life, overloaded Cyclonic Rift over Divination and Gray Merchant
// ("held removal now, not stranded by the line"). The window is the
// strength position, as the decision log recorded it.

func TestRemovalOverLineLeavesAHeldSweep(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-6db07f46-2202-s0.json.gz")
	got := decideLabel(t, DefaultConfig(), in)
	t.Logf("on: %s", got)
	if got == riftOverload {
		t.Errorf("chose %q in the bot's own main, want the sweep held for the end step before its turn", got)
	}
	if strings.HasPrefix(got, "Cast Cyclonic Rift targeting") {
		t.Errorf("chose %q: the held card should be kept, not spent at one pick", got)
	}
	off := DefaultConfig()
	off.SweepWaitsForMyUntap = false
	if got := decideLabel(t, off, in); got != riftOverload {
		t.Errorf("SweepWaitsForMyUntap off chose %q, want the logged %q", got, riftOverload)
	}
}
