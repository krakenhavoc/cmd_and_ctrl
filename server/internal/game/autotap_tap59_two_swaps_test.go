package game

import (
	"slices"
	"testing"
)

// autotap_tap59_two_swaps_test.go — #8443: the held-card search reaches
// a payment two swaps away. The climb and the one-for-one swap each move
// only to a plan that scores better than the one they stand on, and on
// these boards every plan one change away scores worse or the same.

// tap59Lands is a basic or a dual: one tap ability making one mana of
// either colour.
func tap59Lands() map[string][]ManaAbilityShape {
	one := func(c string) []ManaAbilityShape {
		return []ManaAbilityShape{{TapCost: true, Produced: "{" + c + "}", Label: "Add {" + c + "}"}}
	}
	dual := func(a, b string) []ManaAbilityShape {
		return []ManaAbilityShape{{TapCost: true, Produced: "{" + a + "|" + b + "}", Label: "Add {" + a + "} or {" + b + "}"}}
	}
	return map[string][]ManaAbilityShape{
		"Plains": one("W"), "Island": one("U"), "Swamp": one("B"),
		"Underground Sea": dual("U", "B"), "Tundra": dual("W", "U"), "Glacial Fortress": dual("W", "U"),
	}
}

func TestAutoTapReachesAPaymentTwoSwapsAway(t *testing.T) {
	cases := []struct {
		name  string
		lands []string
		held  []string
		want  []string
	}{
		{
			// Plains, Underground Sea and Island strand {U}{W}: Swamp,
			// Island and Tundra pay and leave Plains and Underground Sea,
			// which pay for each held card.
			name:  "three held",
			lands: []string{"Plains", "Underground Sea", "Tundra", "Island", "Swamp"},
			held:  []string{"{U}", "{U}{W}", "{B}"},
			want:  []string{"Swamp", "Island", "Tundra"},
		},
		{
			// Underground Sea, Tundra and Plains strand {U}{U/W}: Tundra,
			// Glacial Fortress and the Swamp leave Underground Sea and
			// Plains, which pay for either held card.
			name:  "hybrid held",
			lands: []string{"Underground Sea", "Tundra", "Plains", "Swamp", "Glacial Fortress"},
			held:  []string{"{U}{U/W}", "{B}"},
			want:  []string{"Tundra", "Glacial Fortress", "Swamp"},
		},
	}
	shapes := tap59Lands()
	for _, tc := range cases {
		for _, reversed := range []bool{false, true} {
			g, p := heldTimingBoard(t, true)
			order := slices.Clone(tc.lands)
			if reversed {
				slices.Reverse(order)
			}
			for _, n := range order {
				pushIntrinsicPermanent(g, p, n, "Land", shapes[n], nil)
			}
			for i, c := range tc.held {
				pushHandSpell(p, "Held "+string(rune('A'+i)), "Instant", c)
			}
			if got := paidLands(t, g, p, "Instant", "{1}{U}{U}"); !sameNames(got, tc.want...) {
				t.Errorf("%s, reversed=%v: tapped %v, want %v", tc.name, reversed, got, tc.want)
			}
		}
	}
}
