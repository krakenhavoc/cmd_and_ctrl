package heuristic

import "testing"

// TestKeptBesideLeavesTheOneShotItsPart is #10296's split of a held
// removal's cost: what base keeps, the one-shot units paying the rest.
func TestKeptBesideLeavesTheOneShotItsPart(t *testing.T) {
	w, u, b, r := manaW, manaU, manaB, manaR
	for _, tc := range []struct {
		name    string
		base    []manaUnit
		cost    string
		oneShot []manaUnit
		want    string // "" for no split
	}{
		{name: "payable already", base: []manaUnit{b, r}, cost: "{B}{R}", want: "{B}{R}"},
		{name: "a Treasure pays the missing colour", base: []manaUnit{w, b}, cost: "{B}{R}", oneShot: []manaUnit{manaAnyColor}, want: "{B}"},
		{name: "Starstorm X=7 on one red land", base: []manaUnit{r, u, u, u, w, w, w, w}, cost: "{7}{R}{R}", oneShot: []manaUnit{manaAnyColor}, want: "{7}{R}"},
		{name: "or one generic", base: []manaUnit{w, w}, cost: "{3}", oneShot: []manaUnit{manaAnyColor}, want: "{2}"},
		{name: "two Treasures", base: []manaUnit{w}, cost: "{1}{R}{R}", oneShot: []manaUnit{manaAnyColor, manaAnyColor}, want: "{1}"},
		{name: "no one-shot", base: []manaUnit{w, b}, cost: "{B}{R}"},
		{name: "still short", base: []manaUnit{w}, cost: "{B}{R}", oneShot: []manaUnit{manaAnyColor}},
		{name: "a colourless one-shot pays no colour", base: []manaUnit{w, b}, cost: "{B}{R}", oneShot: []manaUnit{manaC}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := keptBeside(tc.base, parseManaCost(tc.cost, 0), tc.oneShot)
			if tc.want == "" {
				if ok {
					t.Fatalf("keptBeside = %+v, want no split", got)
				}
				return
			}
			want := parseManaCost(tc.want, 0)
			if !ok || got.generic != want.generic || len(got.colored) != len(want.colored) {
				t.Fatalf("keptBeside = %+v, %v; want %+v", got, ok, want)
			}
			for i := range want.colored {
				if got.colored[i] != want.colored[i] {
					t.Fatalf("keptBeside coloured = %v, want %v", got.colored, want.colored)
				}
			}
		})
	}
}
