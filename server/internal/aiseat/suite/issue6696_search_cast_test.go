package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestSearchAndCastEnginePositions pins #6696's last two judged misses.
// Their frozen views carry what a live view sends since #6696 and nothing
// else new: judged-2474832b-1063-s2 (Archivist of Oghma cast in response
// to an opponent's Harrow, Config.FlashBeforeSearch) and
// judged-8aa5d3bb-658-s2 (Vedalken Archmage before Jhoira's Familiar,
// Config.PriceCastEngines). Each agrees today and misses with its switch
// off.
func TestSearchAndCastEnginePositions(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		"judged-2474832b-1063-s2": func(c *heuristic.Config) { c.FlashBeforeSearch = false },
		"judged-8aa5d3bb-658-s2":  func(c *heuristic.Config) { c.PriceCastEngines = false },
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	found := 0
	for _, p := range loadStrength(t) {
		turnOff, ok := off[p.ID]
		if !ok {
			continue
		}
		found++
		for _, r := range Run(ctx, []Position{p}, cur, RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
			}
		}
		cfg := heuristic.DefaultConfig()
		turnOff(&cfg)
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: with its switch off it still agrees (%q); the switch is not what fixes it", r.ID, r.Label)
			}
		}
	}
	if found != len(off) {
		t.Fatalf("found %d of the %d positions in %s", found, len(off), strengthDir)
	}
}
