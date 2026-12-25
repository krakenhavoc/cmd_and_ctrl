package heuristic

import (
	"strings"
	"testing"
)

// dice_ignore_internal_test.go pins #8112's window as the suite holds it:
// seed 8087200's round 4, Probability Flux on City of the Daleks, heuristic2
// rolled a chaos and a blank (judged-32af449c-733-s2).
func TestDiceIgnoreKeepsTheDaleksChaos(t *testing.T) {
	in := loadStrengthPosition(t, "judged-32af449c-733-s2")
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, "Ignore the blank (die 2)") {
		t.Errorf("chose %q, want the blank ignored", got)
	}
	off := DefaultConfig()
	off.PriceDiceIgnore = false
	if got := decidedLabel(t, off, in); !strings.HasSuffix(got, "Ignore the chaos (die 1)") {
		t.Errorf("with the switch off it chose %q; the test shows nothing", got)
	}
}
