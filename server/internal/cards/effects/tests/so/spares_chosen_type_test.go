package testsso

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// The sweeps that spare the creature type chosen as they resolve say so
// (game.Sweep.SparesChosenType, #7756), and Extinction, which destroys
// that type instead, does not.
func TestSweepsThatSpareTheChosenTypeDeclareIt(t *testing.T) {
	effectstest.NewCatalogGame(t)
	for _, c := range []struct {
		name, oracle string
		spares       bool
	}{
		{"Kindred Dominance", "ccaa44f2-96be-44e2-884f-c31baa3908d5", true},
		{"Kindred Judgment", "b5dce42a-a769-4d7d-b29e-8722f79d4092", true},
		{"Raise the Palisade", "f55a3781-fe33-4301-9bb5-6a54b9c13c4f", true},
		{"Crippling Fear", "e7a7ba65-ad14-41d5-889b-9bbeae9ab3f7", true},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok || spec.Name != c.name {
			t.Fatalf("%s (%s) is not in the catalog under that name", c.name, c.oracle)
		}
		s := spec.Purpose.Sweep
		if s.SparesChosenType != c.spares || !s.Partial {
			t.Errorf("%s: Sweep.SparesChosenType = %v, Partial = %v; want %v and true", c.name, s.SparesChosenType, s.Partial, c.spares)
		}
	}
	extinction, ok := effects.Lookup("f3f01fe8-0a2c-4afa-94d2-268d27c0d252")
	if !ok || extinction.Name != "Extinction" {
		t.Fatalf("Extinction is not in the catalog")
	}
	if extinction.Purpose.Sweep.SparesChosenType {
		t.Errorf("Extinction destroys the chosen type; it must not declare SparesChosenType")
	}
}
