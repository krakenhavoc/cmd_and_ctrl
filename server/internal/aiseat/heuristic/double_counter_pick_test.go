package heuristic

import (
	"strings"
	"testing"
)

// double_counter_pick_test.go is Config.PriceDoubleCounterPicks (#8113,
// double_counter_pick.go): seed 8087102's round 7, Strixhaven Rivalry's
// chaos with Cazur, Ruthless Stalker at five +1/+1 counters, Llanowar
// Elves at one, and lands. The flat pick doubled the counters on a Forest
// and the Elves.
func TestDoubleCountersGoWhereTheCountersAre(t *testing.T) {
	in := loadStrengthPosition(t, "judged-a4b7119b-1310-s3")
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, "targeting Cazur, Ruthless Stalker") {
		t.Errorf("chose %q, want Cazur's five counters doubled", got)
	}
	off := DefaultConfig()
	off.PriceDoubleCounterPicks = false
	if got := decidedLabel(t, off, in); strings.Contains(got, "Cazur") {
		t.Errorf("with the switch off it still chose %q; the test shows nothing", got)
	}
}
