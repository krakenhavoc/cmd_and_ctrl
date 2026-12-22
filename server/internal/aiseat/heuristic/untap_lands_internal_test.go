package heuristic

import "testing"

// #7134: which ability texts untap_lands.go reads as untapping target
// lands only.
func TestUntapLandsLabels(t *testing.T) {
	for label, want := range map[string]bool{
		"{X}, {T}: Untap X target lands.": true,
		"{T}: Untap target land.":         true,
		"{T}: Untap two target lands.":    true,
		"Threshold — {T}: Untap up to three target lands. Activate only if seven or more cards are in your graveyard.":                                   true,
		"+1: Untap target land you control. You may have it become a 3/3 Elemental creature with haste and menace until end of turn. It's still a land.": false,
		"+1: Untap up to one target creature and up to one target land.":                                                                                 false,
		"{T}: Tap target creature.": false,
	} {
		if got := untapLandsLabel(label); got != want {
			t.Errorf("%q: %v, want %v", label, got, want)
		}
	}
}
