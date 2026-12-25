package testsav

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// kwain_each_player_draws_8310_test.go — #8310: Kwain, Itinerant
// Meddler's tap row says each player draws a card, as Temple Bell's does
// (#7764), so the heuristic prices each opponent's card.
func TestKwainDeclaresEachPlayerDraws(t *testing.T) {
	spec, ok := effects.Lookup("ce6a85b5-e249-4582-a6be-ce200da5fd53")
	if !ok {
		t.Fatal("Kwain, Itinerant Meddler is not registered")
	}
	if len(spec.Activated) != 1 {
		t.Fatalf("Kwain has %d activated rows, want 1", len(spec.Activated))
	}
	p := spec.Activated[0].Purpose
	if p.EachPlayerDraws != 1 || p.EachPlayerDrawsX || p.Draws != 0 {
		t.Errorf("Kwain's row declares each_player_draws %d (X %v, draws %d), want 1, no X, no draws of its own", p.EachPlayerDraws, p.EachPlayerDrawsX, p.Draws)
	}
}
