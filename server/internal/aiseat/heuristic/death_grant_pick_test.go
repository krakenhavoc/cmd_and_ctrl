package heuristic

import "testing"

// TestDeathGrantText8192 pins which grant wordings read as a payoff the
// host's death cashes.
func TestDeathGrantText8192(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"target attacking vampire that isn't a demon clavileño — target attacking vampire that isn't a demon becomes a demon and gains a dies trigger", true},
		{"target creature you control gains \"when this creature dies, draw two cards.\"", true},
		{"target creature you control gains \"when this creature dies, create a 1/1 spirit.\"", true},
		{"target creature gains \"when this creature dies, you lose 2 life.\"", false},
		{"target creature you control gets +2/+2 and gains flying", false},
	} {
		if got := deathGrantText(tc.text); got != tc.want {
			t.Errorf("deathGrantText(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}
