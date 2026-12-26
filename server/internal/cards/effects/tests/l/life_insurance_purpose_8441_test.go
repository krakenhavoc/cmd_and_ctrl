package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8441: Life Insurance's dies row declares what one death costs its
// controller, on any player's nontoken creature, so a sweep is charged it.
func TestLifeInsuranceDeclaresWhatADeathCosts(t *testing.T) {
	spec, ok := effects.Lookup("50779f73-c538-4364-aca4-4ab069a00814")
	if !ok {
		t.Fatal("Life Insurance is not registered")
	}
	n := 0
	for _, tr := range spec.Triggered {
		if p := tr.Purpose; p.Fires == game.FiresNontokenCreatureDies {
			n++
			if p.ControllerLosesLife != 1 {
				t.Errorf("the dies row declares controller_loses_life %d, want 1", p.ControllerLosesLife)
			}
		}
	}
	if n != 1 {
		t.Errorf("%d rows fire on nontoken_creature_dies, want 1", n)
	}
}
