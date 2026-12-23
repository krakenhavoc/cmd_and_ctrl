package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #7431 (#3615 judged41): Love Song of Night and Day's chapter III, "put
// a +1/+1 counter on each of up to two target creatures", helps what it
// picks, so its clause is declared Beneficial and a bot puts the counters
// on its own creatures. Chapter I's "target opponent" draws for that
// opponent and stays undeclared.
func TestLoveSongChapterThreeIsBeneficial(t *testing.T) {
	spec, ok := effects.Lookup("9b87b4cd-4fb9-4bb3-b4c0-de1fcc6f44a2")
	if !ok {
		t.Fatal("Love Song of Night and Day is not registered")
	}
	var counters, opponent int
	for _, tr := range spec.Triggered {
		if tr.Targets == nil {
			continue
		}
		for _, c := range tr.Targets.Clauses() {
			switch c.Label {
			case "up to two target creatures":
				counters++
				if !c.Beneficial || c.Harmful {
					t.Errorf("chapter III's clause %q is not declared Beneficial", c.Label)
				}
			case "target opponent":
				opponent++
				if c.Beneficial {
					t.Errorf("chapter I's clause %q is declared Beneficial", c.Label)
				}
			}
		}
	}
	if counters != 1 || opponent != 1 {
		t.Fatalf("found %d chapter III and %d chapter I clauses, want one each", counters, opponent)
	}
}
