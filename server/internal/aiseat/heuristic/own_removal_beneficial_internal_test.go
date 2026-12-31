package heuristic

import (
	"strings"
	"testing"
)

// own_removal_beneficial_internal_test.go is #10392 (own_removal.go,
// onlyRemovesOwn): data195's seed 19510601, round 8, seq 1599. Pantlaza's
// discover 7 offered Ruinous Intrusion, whose only artifact or enchantment
// was the bot's own Sol Ring, and the bot cast it for one +1/+1 counter.
// The window is the strength position, as the decision log recorded it.
func TestDiscoveredRemovalAtOnlyItsOwnPermanentGoesToHand(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-7ee3fdf1-1599-s3.json.gz")
	got := decideLabel(t, DefaultConfig(), in)
	if strings.Contains(got, "Cast Ruinous Intrusion") {
		t.Errorf("chose %q, want the discover declined (the card goes to hand)", got)
	}
	off := DefaultConfig()
	off.OwnRemovalKeepsNoProxy = false
	if got := decideLabel(t, off, in); !strings.Contains(got, "Cast Ruinous Intrusion") {
		t.Errorf("OwnRemovalKeepsNoProxy off chose %q, want the logged cast", got)
	}
}
