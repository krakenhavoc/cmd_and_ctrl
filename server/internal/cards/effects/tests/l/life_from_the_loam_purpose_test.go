package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #6764: Life from the Loam declares the three land cards it takes back, so
// a dredge offer of it is not priced as a bare two-mana sorcery.
func TestLifeFromTheLoamDeclaresItsLands(t *testing.T) {
	spec, ok := effects.Lookup("ac8fba34-512c-4f24-999a-ab72f1ce4acb")
	if !ok || spec.Name != "Life from the Loam" {
		t.Fatal("Life from the Loam is not registered")
	}
	if got := spec.Purpose.ReturnsLandsToHand; got != 3 {
		t.Errorf("ReturnsLandsToHand is %d, want 3", got)
	}
}
