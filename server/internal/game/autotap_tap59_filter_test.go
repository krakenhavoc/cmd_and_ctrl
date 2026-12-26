package game

import (
	"strings"
	"testing"
)

// autotap_tap59_filter_test.go — #8465: a filter land the costed plan
// taps for its {C} can stand in for the Signet that plan funds. The
// costed planner booked Azorius Signet from Mystic Gate's {C}, and the
// retry that leaves a booked costed source out ran only when a costed
// source the plan leaves untapped could stand in, so Tundra into the
// Gate's {W/U} was never tried. Boards from tap59's audit.
func TestAutoTapFundsAFilterLandTheSignetPlanTapsForItsColorless(t *testing.T) {
	cases := []struct {
		board, cost string
		held        []string
		want        []string
	}{
		// {W}{W}: Tundra into Mystic Gate leaves Scrubland for {B} and
		// Azorius Signet, which Scrubland funds, for {U}{W}.
		{"Tundra,Mystic Gate,Scrubland,Azorius Signet", "{W}{W}", []string{"{B}", "{U}{W}"}, []string{"Tundra", "Mystic Gate"}},
		{"Scrubland,Scrubland,Azorius Signet,Mystic Gate", "{W}{W}", []string{"{B}", "{U}{B}", "{1}{W}"}, []string{"Scrubland", "Mystic Gate"}},
		// {U}{U}{B}: one Dimir Aqueduct into Sunken Ruins leaves the other
		// to fund Azorius Signet for {1}{W}{U}.
		{"Dimir Aqueduct,Azorius Signet,Sunken Ruins,Dimir Aqueduct", "{U}{U}{B}", []string{"{1}{W}{U}"}, []string{"Dimir Aqueduct", "Sunken Ruins"}},
	}
	for _, tc := range cases {
		g, p, _ := board7247(t, tc.board)
		for i, c := range tc.held {
			pushHandSpell(p, "Held "+string(rune('A'+i)), "Instant", c)
		}
		if got := paidLands(t, g, p, "Instant", tc.cost); !sameNames(got, tc.want...) {
			t.Errorf("%s from %s, %s held: tapped %v, want %v", tc.cost, tc.board, strings.Join(tc.held, " "), got, tc.want)
		}
	}
}
