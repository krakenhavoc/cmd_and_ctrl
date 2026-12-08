package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// companions_list_view_test.go — S9-05 (#6479): a seat with several
// companions waiting (The Keeper of Kaldra adds three) lists them all in
// `companions`, each public, each {3} row its owner's.

type companionsListCollection struct{ cards []game.Card }

func (c companionsListCollection) Search(string, int) []game.Card { return nil }
func (c companionsListCollection) Named(name string) (game.Card, bool) {
	for _, x := range c.cards {
		if x.Name == name {
			return x, true
		}
	}
	return game.Card{}, false
}
func (c companionsListCollection) Suggest(func(game.Card) bool) {}

func TestSeveralCompanionsAreListedAndEachRowIsTheOwners(t *testing.T) {
	g, first := companionViewGame(t)
	prev := game.OutsideCollection
	game.OutsideCollection = companionsListCollection{cards: []game.Card{
		{Name: "Helm of Kaldra", TypeLine: "Legendary Artifact — Equipment", ManaCost: "{3}"},
		{Name: "Sword of Kaldra", TypeLine: "Legendary Artifact — Equipment", ManaCost: "{5}"},
	}}
	t.Cleanup(func() { game.OutsideCollection = prev })
	owner, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		g.AddCompanionsFromOutsideForEffect(owner.ID, []string{"Helm of Kaldra", "Sword of Kaldra"})
	})
	for _, tc := range []struct {
		viewer  string
		wantRow bool
	}{
		{owner.ID.String(), true},
		{opp.ID.String(), false},
	} {
		v := ViewOfGameFor(g, tc.viewer)
		s := v.Seats[0]
		if s.Companion == nil || s.Companion.InstanceID != first.String() {
			t.Fatalf("viewer %s: companion %+v, want the revealed one first", tc.viewer, s.Companion)
		}
		if len(s.Companions) != 3 || s.Companions[0].InstanceID != first.String() ||
			s.Companions[1].Name != "Helm of Kaldra" || s.Companions[2].Name != "Sword of Kaldra" {
			t.Fatalf("viewer %s: companions %+v, want all three in order", tc.viewer, s.Companions)
		}
		for _, c := range s.Companions {
			has := false
			for _, sa := range c.SpecialActions {
				has = has || sa.Kind == string(game.SpecialActionCompanion)
			}
			if has != tc.wantRow {
				t.Errorf("viewer %s: %s {3} row %v, want %v", tc.viewer, c.Name, has, tc.wantRow)
			}
		}
		if len(v.Seats[1].Companions) != 0 {
			t.Errorf("viewer %s: seat 1 lists companions", tc.viewer)
		}
	}
}
