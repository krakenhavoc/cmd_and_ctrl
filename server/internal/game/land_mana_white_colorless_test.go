package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// land_mana_white_colorless_test.go pins Quarum Trench Gnomes' replacement
// (S82 OLD b866, #5639): what the one chosen Plains makes when it is tapped
// for mana. The card is pinned in cards/effects.

func TestLandManaWhiteToColorlessRewritesOnlyThatLandsWhiteMana(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	chosen, other, dual := uuid.New(), uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(Card{InstanceID: chosen, Name: "Plains", TypeLine: "Basic Land — Plains", Owner: me, Controller: me})
		g.Battlefield.PushTop(Card{InstanceID: other, Name: "Plains", TypeLine: "Basic Land — Plains", Owner: me, Controller: me})
		g.Battlefield.PushTop(Card{InstanceID: dual, Name: "Dual", TypeLine: "Land", Owner: me, Controller: me})
		if !g.LandProducesColorlessInsteadOfWhiteForEffect(uuid.Nil, chosen, me, "Quarum Trench Gnomes") {
			t.Fatal("the replacement was not registered")
		}
		if g.LandProducesColorlessInsteadOfWhiteForEffect(uuid.Nil, uuid.New(), me, "gone") {
			t.Fatal("a card that is not on the battlefield got a record")
		}
	})
	for _, tc := range []struct {
		name    string
		source  uuid.UUID
		fromTap bool
		in      []string
		want    []string
	}{
		{"the chosen Plains makes colourless", chosen, true, []string{"W"}, []string{"C"}},
		{"white only; green stays", chosen, true, []string{"W", "G"}, []string{"C", "G"}},
		{"already colourless", chosen, true, []string{"C"}, []string{"C"}},
		{"another Plains is untouched", other, true, []string{"W"}, []string{"W"}},
		{"a land that is not the chosen one", dual, true, []string{"W"}, []string{"W"}},
		{"not tapped for mana", chosen, false, []string{"W"}, []string{"W"}},
	} {
		var got []string
		g.ReadSnapshot(func() { got = g.producedManaPreviewLocked(me, tc.source, tc.in, tc.fromTap) })
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v became %v, want %v", tc.name, tc.in, got, tc.want)
		}
	}
}
