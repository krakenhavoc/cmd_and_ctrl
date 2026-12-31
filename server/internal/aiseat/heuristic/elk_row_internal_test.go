package heuristic

import "testing"

// elkRowBase reads the set base stats from a row's text (#10364).
func TestElkRowBaseReadsTheSetStats(t *testing.T) {
	cases := []struct {
		label      string
		pow, tough int
		ok         bool
	}{
		{"+1: Target artifact or creature loses all abilities and becomes a green Elk creature with base power and toughness 3/3.", 3, 3, true},
		{"{1}: Target creature loses all abilities and becomes a blue Frog with base power and toughness 1/1 until end of turn.", 0, 0, false},
		{"+1: Target creature gets +2/+2 until end of turn.", 0, 0, false},
		{"Target creature loses all abilities and has base power and toughness 1/1.", 0, 0, false},
	}
	for _, c := range cases {
		pow, tough, ok := elkRowBase(c.label)
		if pow != c.pow || tough != c.tough || ok != c.ok {
			t.Errorf("elkRowBase(%q) = %d, %d, %v; want %d, %d, %v", c.label, pow, tough, ok, c.pow, c.tough, c.ok)
		}
	}
}
