package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #9672: Teferi, Master of Time's −10 declared only that it is value, so
// the heuristic priced −10 loyalty for nothing and left Teferi at 17 to 21
// loyalty (judged119, seed 11910123). It declares the two turns it takes.
func TestTeferiMasterOfTimeUltimateDeclaresTwoTurns(t *testing.T) {
	spec, ok := effects.Lookup("e802fb53-7cf5-46bc-8a0b-f99cf5c20f74")
	if !ok || len(spec.Activated) != 3 {
		t.Fatal("Teferi, Master of Time is not registered with three loyalty rows")
	}
	if p := spec.Activated[2].Purpose; p.ExtraTurns != 2 {
		t.Errorf("Teferi's −10 declares %+v, want two extra turns", p)
	}
}
