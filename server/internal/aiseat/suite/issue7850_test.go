package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestBlocks7850Position pins #7850: Wurmcoil Engine trades with Sun
// Titan for its two Wurms, counted at full worth
// (Config.BlockOwnDeathTokensFull). It is missed with the switch off.
// judged-02de36a7-1645-s1 (#7636) still passes with it on.
func TestBlocks7850Position(t *testing.T) {
	off := func(c *heuristic.Config) { c.BlockOwnDeathTokensFull = false }
	seen := 0
	for _, p := range loadStrength(t) {
		switch p.ID {
		case "judged-3b87c178-1365-s2":
			seen++
			if r := decide7636(p, nil); r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
			}
			if r := decide7636(p, off); r.Outcome == OutcomeAgree {
				t.Errorf("%s: passes with the switch off; the switch is not what fixes it", r.ID)
			}
		case "judged-02de36a7-1645-s1":
			seen++
			if r := decide7636(p, nil); r.Outcome != OutcomeAgree {
				t.Errorf("%s: chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
	}
	if seen != 2 {
		t.Fatalf("found %d of the 2 positions in %s", seen, strengthDir)
	}
}
