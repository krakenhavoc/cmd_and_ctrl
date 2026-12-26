package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #8543: Unburial Rites declares that its graveyard target enters the
// battlefield, as Dread Return and Animate Dead do, so the bot's
// reanimation plans (an Entomb pick, a discard's gains, a tutor's pick,
// fuel) count it. Victimize stays undeclared: its return needs a creature
// sacrificed as it resolves, which no purpose field says yet.
func TestUnburialRitesDeclaresItReanimates(t *testing.T) {
	for _, c := range []struct{ name, oracle string }{
		{"Unburial Rites", "d48e1545-7997-45ed-83a1-aee45b3d3d20"},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Fatalf("%s is not registered", c.name)
		}
		ts := spec.Purpose.Targets
		if ts == nil || len(ts.List()) != 1 || ts.List()[0] != effects.Reanimates(0) {
			t.Errorf("%s declares %+v, want its graveyard target reanimated", c.name, ts)
		}
	}
}
