package testsi

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #7451: Inscription of Abundance's "target player gains X life" helps
// the player it picks, so its clause is declared Beneficial and a bot
// does not price the gain at an opponent as damage. #7973: the counters
// bullet helps the creature it picks too. The fight keeps its
// declarations.
func TestInscriptionOfAbundanceLifeIsBeneficial(t *testing.T) {
	spec, ok := effects.Lookup("a5e28749-18ea-4a2b-b7d9-905cf2913d4e")
	if !ok {
		t.Fatal("Inscription of Abundance is not registered")
	}
	if spec.Modes == nil || len(spec.Modes.Options) != 3 {
		t.Fatal("Inscription of Abundance has no three modes")
	}
	for i, o := range spec.Modes.Options {
		if o.Targets == nil {
			t.Fatalf("mode %d (%q) has no targets", i, o.Label)
		}
		for j, c := range o.Targets.Clauses() {
			if want := i == 0 || i == 1; c.Beneficial != want || c.Harmful {
				t.Errorf("mode %d clause %d (%q): Beneficial %v, Harmful %v; want Beneficial %v", i, j, c.Label, c.Beneficial, c.Harmful, want)
			}
		}
	}
}
