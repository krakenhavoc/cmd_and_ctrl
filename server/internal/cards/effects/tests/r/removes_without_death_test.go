package testsr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #6850: removal that takes a creature away without it dying declares
// RemovesByExile, as an exile does, so the bot sacrifices its creature
// in response for the death triggers the removal would lose: Chaos
// Warp's shuffle into a library, and Vraska, Betrayal's Sting's −2,
// which turns the creature into a Treasure (M3 30305, Sun Titan).
func TestRemovalWithoutDeathDeclaresItself(t *testing.T) {
	warp, ok := effects.Lookup("07a0cba9-8768-4fd9-a3d5-b0f83b4bf8e8")
	if !ok || warp.Name != "Chaos Warp" {
		t.Fatalf("Chaos Warp is not registered under its oracle id")
	}
	if !warp.Purpose.RemovesByExile {
		t.Errorf("Chaos Warp does not declare RemovesByExile")
	}
	vraska, ok := effects.Lookup("05d09c55-f551-4cb4-a8d2-4811dccc848d")
	if !ok || vraska.Name != "Vraska, Betrayal's Sting" || len(vraska.Activated) != 3 {
		t.Fatalf("Vraska, Betrayal's Sting is not registered with its three loyalty abilities")
	}
	if p := vraska.Activated[1].Purpose; !p.RemovesByExile {
		t.Errorf("Vraska's −2 declares %+v, want RemovesByExile", p)
	}
	if p := vraska.Activated[0].Purpose; p.RemovesByExile {
		t.Errorf("Vraska's 0 declares RemovesByExile")
	}
}
