package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestCopyEntry8699Position pins #8699's position, missed with its switch
// off: Satya, Aetherflux Genius attacks past the reserve at 9 life, since
// her token copy of Pyrogoyf deals 5 twice as it enters
// (Config.AttackCopyEntry).
func TestCopyEntry8699Position(t *testing.T) {
	runCopyEntryPositions(t, map[string]func(*heuristic.Config){
		"judged-ea0a9fdb-1166-s2": func(c *heuristic.Config) { c.AttackCopyEntry = false },
	})
}

// runCopyEntryPositions checks each position passes today and misses with
// its switch off.
func runCopyEntryPositions(t *testing.T, off map[string]func(*heuristic.Config)) {
	t.Helper()
	var positions []Position
	for _, p := range loadStrength(t) {
		if off[p.ID] != nil {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(off) {
		t.Fatalf("found %d of the %d positions in %s", len(positions), len(off), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	for _, p := range positions {
		cfg := heuristic.DefaultConfig()
		off[p.ID](&cfg)
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: passes with its switch off; the switch is not what fixes it", r.ID)
			}
		}
	}
}
