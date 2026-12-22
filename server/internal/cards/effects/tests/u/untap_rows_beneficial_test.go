package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #7215: Kiora's Follower's and Ioreth of the Healing House's untaps help
// what they pick, as #6715's Kiora, Behemoth Beckoner and Arbor Elf
// rows do, so every clause of their activated abilities is declared
// Beneficial and a bot aims them at its own permanents.
func TestUntapRowsAreBeneficial(t *testing.T) {
	for _, tc := range []struct {
		oracle, name string
	}{
		{"22c044ad-77d7-4c93-953d-e2daa9686ff7", "Kiora's Follower"},
		{"af6e4c3e-0276-4f72-9a70-25868fe8bba5", "Ioreth of the Healing House"},
	} {
		spec, ok := effects.Lookup(tc.oracle)
		if !ok {
			t.Fatalf("%s is not registered", tc.name)
		}
		if len(spec.Activated) == 0 {
			t.Fatalf("%s has no activated ability", tc.name)
		}
		for j, a := range spec.Activated {
			if a.Targets == nil {
				t.Fatalf("%s: ability %d has no targets", tc.name, j)
			}
			for i, c := range a.Targets.Clauses() {
				if !c.Beneficial || c.Harmful {
					t.Errorf("%s: ability %d clause %d (%q) is not declared Beneficial", tc.name, j, i, c.Label)
				}
			}
		}
	}
}
