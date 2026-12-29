package heuristic

import (
	"strings"
	"testing"
)

// judged129, seed 12910305 (mono-blue-artifacts, izzet-spellslinger,
// orzhov-aristocrats, gruul-counters), round 8 cleanup, seq 1526: 15 cards
// and 8 lands, 8 to discard. Develop pitched Mana Drain and kept
// Counterspell and Negate (#9983).
func TestCleanupKeepsManaDrainOverItsPlainTwins(t *testing.T) {
	in := loadTestdataInput(t, "testdata/judged129-mana-drain-discard.json.gz")
	off := choseWith(t, in, func(c *Config) { c.DiscardTwinCountsRefund = false })
	if !strings.Contains(off, "Mana Drain") {
		t.Fatalf("with the switch off the discard is %q: it no longer pitches Mana Drain, so this test shows nothing", off)
	}
	if on := choseWith(t, in, nil); strings.Contains(on, "Mana Drain") {
		t.Errorf("discard is %q, want Mana Drain kept over Counterspell and Negate", on)
	}
}
