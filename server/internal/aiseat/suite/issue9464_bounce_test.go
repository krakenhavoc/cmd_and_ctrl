package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestJacesBounceTakesTheCounters pins Config.PriceBounceTempo (#9464) on
// the game it was reported from: Jace, the Mind Sculptor's -1 goes at the
// creature made of counters, and without the switch at one its controller
// casts again the next turn.
func TestJacesBounceTakesTheCounters(t *testing.T) {
	const id = "bounce-price-b2fe74fa-1901-s0"
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d of position %s in %s", len(positions), id, strengthDir)
	}
	cfg := heuristic.DefaultConfig()
	for _, on := range []bool{true, false} {
		cfg.PriceBounceTempo = on
		for _, r := range Run(context.Background(), positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if agree := r.Outcome == OutcomeAgree; agree != on {
				t.Errorf("PriceBounceTempo %v: chose %q", on, r.Label)
			}
		}
	}
}
