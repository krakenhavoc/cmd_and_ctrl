package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7147: Dread Return says it is cast from the graveyard; Zombify does not.
func TestCardCastsFromGraveyard(t *testing.T) {
	g := buildActiveGame(t)
	for _, tc := range []struct {
		name, oracle string
		want         bool
	}{
		{"Dread Return", "352b64d2-2ae5-44ee-a64f-94932ef545d3", true},
		{"Tower", "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", false},
	} {
		c := rowsFixtureCard(tc.name, "Sorcery", tc.oracle, g.Seats[0].ID)
		if got := game.CardCastsFromGraveyard(c); got != tc.want {
			t.Errorf("%s: casts from graveyard %v, want %v", tc.name, got, tc.want)
		}
	}
}
