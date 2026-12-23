package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestWhisperwoodWindowsKeepTheElemental pins judged42's two windows
// (#7438): judged-0373f8f3-1810-s2 (seed 7481602, round 11, its own
// second main) and judged-5a261eed-1970-s1 (seed 7482803, round 11, in
// answer to a stun). With the switch the bot keeps Whisperwood
// Elemental; off, it sacrifices it.
func TestWhisperwoodWindowsKeepTheElemental(t *testing.T) {
	for _, id := range []string{"judged-0373f8f3-1810-s2", "judged-5a261eed-1970-s1"} {
		in := loadStrengthPosition(t, id)
		pick := func(cfg Config) string {
			d, err := NewWithConfig(cfg).Decide(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			return in.Moves[d.Index].Label
		}
		const sac = "Whisperwood Elemental: Sacrifice this creature"
		if got := pick(DefaultConfig()); strings.HasPrefix(got, sac) {
			t.Errorf("%s: the bot chose %q with nothing threatening it", id, got)
		}
		off := DefaultConfig()
		off.ChargeCreatureSelfSacrifice = false
		if got := pick(off); !strings.HasPrefix(got, sac) {
			t.Errorf("%s: switch off, the bot chose %q; the test no longer shows the difference", id, got)
		}
	}
}
