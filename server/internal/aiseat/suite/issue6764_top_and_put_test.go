package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestTheLandGoesOnTopAndTheDesertIsPut pins #6764's two judged35 windows.
// Brainstorm with four lands out puts the only land in hand over Ugin, the
// Spirit Dragon (Config.LandOnTopOfUncastable), and Kynaios and Tiro's
// offer is taken with the Desert that Hazezon, Shaper of Sand pays for
// (Config.PutSeesLandSubtype). Each switch off, its window is missed again.
// #7331's DrawFitsMana fixes the first on its own, so both are off for it.
func TestTheLandGoesOnTopAndTheDesertIsPut(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		"judged-ea93e63b-810-s3":  func(c *heuristic.Config) { c.LandOnTopOfUncastable, c.DrawFitsMana = false, false },
		"judged-a747fe19-2654-s1": func(c *heuristic.Config) { c.PutSeesLandSubtype = false },
	}
	ctx := context.Background()
	found := 0
	for _, p := range loadStrength(t) {
		turnOff := off[p.ID]
		if turnOff == nil {
			continue
		}
		found++
		one := []Position{p}
		if r := Run(ctx, one, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
		cfg := heuristic.DefaultConfig()
		turnOff(&cfg)
		if r := Run(ctx, one, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
	if found != len(off) {
		t.Fatalf("found %d of the %d #6764 positions in %s", found, len(off), strengthDir)
	}
}
