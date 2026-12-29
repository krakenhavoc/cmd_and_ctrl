package heuristic

import (
	"maps"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func TestHandLandColoursReadsTheFetchRow(t *testing.T) {
	fetch := func(label string) *protocol.CardView {
		return &protocol.CardView{Name: "fetch", TypeLine: "Land", AbilityRows: []protocol.AbilityRowView{{
			Label: label, SacrificeSelf: true, Purpose: &protocol.PurposeView{Lands: 1},
		}}}
	}
	for _, tc := range []struct {
		name, label string
		on          []string
		wildOn      bool
	}{
		{"Polluted Delta", "{T}, Pay 1 life, Sacrifice this land: Search your library for an Island or Swamp card, put it onto the battlefield, then shuffle.", []string{"B", "U"}, false},
		{"Prismatic Vista", "{T}, Pay 1 life, Sacrifice this land: Search your library for a basic land card, put it onto the battlefield, then shuffle.", nil, true},
		{"Evolving Wilds", "{T}, Sacrifice this land: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.", nil, true},
	} {
		c := fetch(tc.label)
		colors, wild := handLandColours(c, true)
		got := slices.Sorted(maps.Keys(colors))
		if wild != tc.wildOn || !slices.Equal(got, tc.on) {
			t.Errorf("%s on: colours %v wild %v, want %v wild %v", tc.name, got, wild, tc.on, tc.wildOn)
		}
		if colors, wild := handLandColours(c, false); !wild || len(colors) != 0 {
			t.Errorf("%s off: colours %v wild %v, want any colour as before", tc.name, colors, wild)
		}
	}
	// A land with no land-search row and no mana ability stays any colour.
	if _, wild := handLandColours(&protocol.CardView{Name: "Exotic Orchard", TypeLine: "Land"}, true); !wild {
		t.Error("a land with no fetch row read as a fixed colour")
	}
}
