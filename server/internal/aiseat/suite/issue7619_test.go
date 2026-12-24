package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestClampPositions7619 pins #7619's five fixed judged windows, each with the
// switch that fixes it (heuristic/clamp_host.go).
func TestClampPositions7619(t *testing.T) {
	host := func(c *heuristic.Config) { c.ClampHostByGain = false }
	off := map[string]func(*heuristic.Config){
		"judged-ac3bec77-613-s1":  host,
		"judged-387f4bf0-1478-s3": host,
		"judged-7a8f723e-1465-s2": host,
		"judged-bebcd802-2528-s2": host,
		"judged-e722502e-419-s3":  func(c *heuristic.Config) { c.SacrificeReadsClamps = false },
	}
	ctx := context.Background()
	found := 0
	for _, p := range loadStrength(t) {
		sw := off[p.ID]
		if sw == nil {
			continue
		}
		found++
		for _, r := range Run(ctx, []Position{p}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
		cfg := heuristic.DefaultConfig()
		sw(&cfg)
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: with its switch off it still agrees; the switch is not what fixes it", r.ID)
			}
		}
	}
	if found != len(off) {
		t.Fatalf("found %d of %d #7619 positions in %s", found, len(off), strengthDir)
	}
}
