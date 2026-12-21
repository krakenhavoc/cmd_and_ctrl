package testsi

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #7081: Jace, the Mind Sculptor's 0 declared nothing, so the heuristic
// kept it at the flat activation price and used it in 0 of 18 windows in
// #3615's precons4 sweep. It declares the one card it nets.
func TestJaceTheMindSculptorZeroDeclaresItsDraw(t *testing.T) {
	spec, ok := effects.Lookup("7f77a84e-5a4b-4834-aefa-3cecc175ae8e")
	if !ok || len(spec.Activated) != 4 {
		t.Fatal("Jace, the Mind Sculptor is not registered with four loyalty rows")
	}
	if p := spec.Activated[1].Purpose; p.Draws != 1 {
		t.Errorf("Jace's 0 declares %+v, want one draw", p)
	}
}
