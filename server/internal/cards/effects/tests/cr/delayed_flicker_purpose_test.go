package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// TestDisorderInTheCourtDeclaresItsEndStepReturn holds #9586: Disorder in
// the Court returns what it exiles at the next end step, so each of its X
// picks declares a delayed flicker. Undeclared, the bot priced two
// opposing creatures that come back at its own end step as removed for
// good (seed 13390300 T4, +7.10).
func TestDisorderInTheCourtDeclaresItsEndStepReturn(t *testing.T) {
	const oracle = "5e7586dd-d42e-4ac6-adb8-d46b6cdef923"
	spec, ok := effects.Lookup(oracle)
	if !ok || spec.Name != "Disorder in the Court" {
		t.Fatalf("Disorder in the Court is not in the catalog under %s", oracle)
	}
	ts := spec.Purpose.Targets.List()
	if len(ts) != 1 || ts[0].Slot != 0 || !ts[0].FlickersLater {
		t.Errorf("Disorder in the Court declares %+v, want one delayed flicker at slot 0", ts)
	}
}
