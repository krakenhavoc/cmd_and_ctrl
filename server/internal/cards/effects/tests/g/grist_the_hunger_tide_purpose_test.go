package testsg

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #7081: Grist, the Hunger Tide's −2 declares what its optional
// sacrifice buys, so the heuristic prices the activation and answers its
// "you may sacrifice a creature" prompt.
func TestGristMinusTwoDeclaresItsSacrificePayoff(t *testing.T) {
	spec, ok := effects.Lookup("0efb0d7e-dea0-4817-a243-15066e9ef333")
	if !ok || len(spec.Activated) != 3 {
		t.Fatal("Grist, the Hunger Tide is not registered with three loyalty rows")
	}
	sp := spec.Activated[1].Purpose.SacrificePayoff
	if sp == nil || !sp.DestroysCreatureOrPlaneswalker {
		t.Errorf("Grist's −2 declares %+v, want a sacrifice payoff that destroys a creature or planeswalker", sp)
	}
}
