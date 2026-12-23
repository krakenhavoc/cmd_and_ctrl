package heuristic

import (
	"context"
	"strings"
	"testing"
)

// The rule reads only rows whose whole text is the untap: a row that
// also does something else is left to the rest of the policy.
func TestUntapPermanentLabelReadsOnlyAWholeUntap(t *testing.T) {
	for label, want := range map[string]bool{
		"{T}: Untap another target permanent.":                                                                                         true,
		"Kiora's Follower — {T}: Untap another target permanent.":                                                                      true,
		"{3}, {T}: Untap target creature.":                                                                                             true,
		"{1}, {T}: Untap another target artifact.":                                                                                     true,
		"{T}: Untap another target permanent you control.":                                                                             true,
		"{0}: Untap target attacking creature you control and remove it from combat.":                                                  false,
		"{T}: Untap target Griffin. If it's a creature, it gets +1/+1 until end of turn.":                                              false,
		"{T}: Untap target attacking creature. Prevent all combat damage that would be dealt to and dealt by that creature this turn.": false,
	} {
		if got := untapPermanentLabel(label); got != want {
			t.Errorf("%q: %v, want %v", label, got, want)
		}
	}
}

// TestKiorasFollowerWindowCracksTheClue pins judged39's
// judged-fb7e8856-1889-s2 (seed 7390111, round 11): with the switch the
// bot does not untap its untapped Chasm Skulker; off, it does.
func TestKiorasFollowerWindowCracksTheClue(t *testing.T) {
	in := loadStrengthPosition(t, "judged-fb7e8856-1889-s2")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	const follower = "Kiora's Follower: {T}: Untap another target permanent."
	if got := pick(DefaultConfig()); strings.HasPrefix(got, follower) {
		t.Errorf("the bot chose %q: it untaps a permanent that is already untapped", got)
	}
	off := DefaultConfig()
	off.IdleUntapPicks = false
	if got := pick(off); !strings.HasPrefix(got, follower) {
		t.Errorf("switch off: the bot chose %q; the test no longer shows the difference", got)
	}
}
