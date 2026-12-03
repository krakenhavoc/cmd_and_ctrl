package game

import "testing"

// planar_s7_02_test.go — seam S7-02 (#6479): the planar type-line readers
// accept the Secret Lair planes' mixed-case spelling and a Kindred plane,
// and never read a planeswalker or a Rank card as planar.
func TestS702PlanarTypeLines(t *testing.T) {
	for _, tc := range []struct {
		line        string
		plane, phen bool
	}{
		{"Plane — Zendikar", true, false},
		{"pLAnE — sECreT LaIR", true, false},
		{"Kindred Plane — New Coopenna Pigeon", true, false},
		{"Phenomenon", false, true},
		{"pHeNoMeNoN", false, true},
		{"Planeswalker — Duck", false, false},
		{"Legendary Planeswalker — Jace", false, false},
		{"Rank", false, false},
		{"", false, false},
	} {
		if got := IsPlaneTypeLine(tc.line); got != tc.plane {
			t.Errorf("IsPlaneTypeLine(%q) = %v", tc.line, got)
		}
		if got := IsPhenomenonTypeLine(tc.line); got != tc.phen {
			t.Errorf("IsPhenomenonTypeLine(%q) = %v", tc.line, got)
		}
	}
	if !isPhenomenonCard(&Card{TypeLine: "PHENOMENON"}) || isPhenomenonCard(&Card{TypeLine: "pLAnE — sECreT LaIR"}) {
		t.Error("isPhenomenonCard misreads a mixed-case type line")
	}
}
