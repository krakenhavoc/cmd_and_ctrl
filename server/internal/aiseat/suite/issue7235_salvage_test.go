package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestBlocksCountWhatTheyKeepAndStop pins #7235's second slice on the
// real windows: Startled Relic Sloth blocks a Goblin Army with Divine
// Resilience in hand (Config.BlockSpendsSaves), and Lurking Green Dragon
// trades with Orochi Soul-Reaver before its hit trigger
// (Config.BlockStopsHits). Each is missed with its own switch off.
func TestBlocksCountWhatTheyKeepAndStop(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		"judged-4945f50a-1980-s1": func(c *heuristic.Config) { c.BlockSpendsSaves = false },
		"judged-34cf072f-1598-s2": func(c *heuristic.Config) { c.BlockStopsHits = false },
	}
	n := 0
	for _, p := range loadStrength(t) {
		tweak, ok := off[p.ID]
		if !ok {
			continue
		}
		n++
		for _, on := range []bool{true, false} {
			cfg := heuristic.DefaultConfig()
			if !on {
				tweak(&cfg)
			}
			r := Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
			if (r.Outcome == OutcomeAgree) != on {
				t.Errorf("%s: switch %v: chose %q", p.ID, on, r.Label)
			}
		}
	}
	if n != len(off) {
		t.Fatalf("found %d of %d positions", n, len(off))
	}
}
