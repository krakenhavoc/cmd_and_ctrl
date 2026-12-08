package game

import "testing"

// ColorsExactly is "a Grixis spell" ("exactly blue, black, and red", The
// King of Grixis, S82 GAP9 h002): the card's colours are the named ones, no
// more and no fewer, in any order; empty constrains nothing, and a face
// decides it.
func TestPermissionFilterColorsExactlyIsTheWholeColourSet(t *testing.T) {
	f := PermissionFilter{ColorsExactly: "UBR"}
	for _, tc := range []struct {
		name, cost string
		want       bool
	}{
		{"grixis", "{U}{B}{R}", true},
		{"grixis in another order", "{1}{R}{U}{B}", true},
		{"hybrid grixis", "{U/B}{R}", true},
		{"two of the three", "{U}{B}", false},
		{"four colours", "{U}{B}{R}{G}", false},
		{"another three", "{U}{B}{G}", false},
		{"colorless", "{3}", false},
	} {
		c := Card{Name: tc.name, TypeLine: "Instant", ManaCost: tc.cost}
		if got := f.Matches(c); got != tc.want {
			t.Errorf("%s (%s): Matches = %v, want %v", tc.name, tc.cost, got, tc.want)
		}
	}
	if !(PermissionFilter{}).Matches(Card{TypeLine: "Instant", ManaCost: "{G}"}) {
		t.Error("an empty ColorsExactly constrains nothing")
	}
	if f.faceBlind() {
		t.Error("an exact colour set is a clause a card's face decides")
	}
}
