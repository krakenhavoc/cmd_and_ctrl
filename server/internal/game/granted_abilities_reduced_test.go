package game

import "testing"

// S82 seam S8-09 (#6479): a granted row's "its mana cost minus {N}"
// (AbilityCost.ManaFromSourceReducedBy) takes generic mana only, never
// below {0} (CR 118.7, 118.7a).
func TestManaCostReducedByTakesGenericOnly(t *testing.T) {
	for _, tc := range []struct {
		cost string
		n    int
		want string
	}{
		{"{3}{G}{G}", 2, "{1}{G}{G}"},
		{"{1}{G}", 2, "{G}"},
		{"{W}{W}", 4, "{W}{W}"},
		{"{2}", 2, "{0}"},
		{"{5}{U}", 0, "{5}{U}"},
		{"", 2, ""},
	} {
		if got := manaCostReducedBy(tc.cost, tc.n); got != tc.want {
			t.Errorf("manaCostReducedBy(%q, %d) = %q, want %q", tc.cost, tc.n, got, tc.want)
		}
	}
}
