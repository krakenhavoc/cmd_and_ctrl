package heuristic

import "testing"

// untap_swap_internal_test.go covers untap_swap.go's wording (#8081).
func TestTapUntapRowWording(t *testing.T) {
	for label, want := range map[string]bool{
		"{T}: Untap another target permanent.":                                        true,
		"Kiora's Follower — {T}: Untap another target permanent.":                     true,
		"{3}, {T}: Untap target creature.":                                            true,
		"{1}: Untap target artifact.":                                                 false,
		"{T}: Untap target attacking creature you control and remove it from combat.": false,
		"{T}: Add {G}.": false,
	} {
		if got := tapUntapRow(label); got != want {
			t.Errorf("%q: got %v, want %v", label, got, want)
		}
	}
}
