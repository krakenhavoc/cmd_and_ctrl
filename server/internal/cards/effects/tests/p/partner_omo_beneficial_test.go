package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #7098: Omo, Queen of Vesuva's everything counters and the partner-with
// tutor (Ukkima, Cazur) help what they pick, so their clauses are
// declared Beneficial and a bot aims them at its own land, creature and
// self.
func TestPicks1ClausesAreBeneficial(t *testing.T) {
	for _, tc := range []struct {
		oracle, name string
	}{
		{"021b91ea-18d8-4b50-97da-dd003380cd68", "Omo, Queen of Vesuva"},
		{"b8c3cb84-0a30-420d-8fc3-bb85ce69b5e8", "Ukkima, Stalking Shadow"},
		{"ccfc74f7-bf32-4201-ad8f-f552ed7f96f8", "Cazur, Ruthless Stalker"},
	} {
		spec, ok := effects.Lookup(tc.oracle)
		if !ok {
			t.Fatalf("%s is not registered", tc.name)
		}
		tr := spec.Triggered[0]
		if tr.Targets == nil {
			t.Fatalf("%s: its first trigger has no targets", tc.name)
		}
		for i, c := range tr.Targets.Clauses() {
			if !c.Beneficial || c.Harmful {
				t.Errorf("%s: clause %d (%q) is not declared Beneficial", tc.name, i, c.Label)
			}
		}
	}
}
