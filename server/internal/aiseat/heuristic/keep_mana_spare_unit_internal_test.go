package heuristic

import (
	"slices"
	"testing"
)

// A picked source's spare mana pays a later symbol only when that very
// unit makes it: Arixmethes, Slumbering Isle's {G}{U} that paid one {G}
// has a {U} left, not a second {G}. tap110 (seed 11010801, seq 448, #10068): the
// plan's reserve took Arixmethes and an Island for Deathmist Raptor's
// {1}{G}{G}, which they can't pay.
func TestPayWithSpendsOnlyTheSpareUnit(t *testing.T) {
	k := &manaKeep{sources: []keepSource{
		{id: "island", units: []manaUnit{manaU}, colours: 1},
		{id: "arixmethes", units: []manaUnit{manaG, manaU}, colours: 2, base: 1, creature: true},
		{id: "forest", units: []manaUnit{manaG}, colours: 1},
	}}
	for _, tc := range []struct {
		name      string
		cost      manaCost
		creatures bool
		want      []string
	}{
		{"{1}{G}{G}, creature first", manaCost{generic: 1, colored: []manaUnit{manaG, manaG}}, true, []string{"arixmethes", "forest"}},
		{"{G}{U}, creature first", manaCost{colored: []manaUnit{manaG, manaU}}, true, []string{"arixmethes"}},
		{"{1}{G}{G}", manaCost{generic: 1, colored: []manaUnit{manaG, manaG}}, false, []string{"arixmethes", "forest"}},
	} {
		pick, ok := k.payWithOrder(tc.cost, map[int]bool{}, 0, true, tc.creatures)
		if !ok {
			t.Fatalf("%s: not paid", tc.name)
		}
		var got []string
		for _, p := range pick {
			got = append(got, k.sources[p.idx].id)
		}
		slices.Sort(got)
		want := slices.Sorted(slices.Values(tc.want))
		if !slices.Equal(got, want) {
			t.Errorf("%s: picked %v, want %v", tc.name, got, want)
		}
	}
}
