package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestClampBody7146Positions pins #7146's Cloud of Faeries windows to
// ClampBodyBySize.
func TestClampBody7146Positions(t *testing.T) {
	body := func(c *heuristic.Config) { c.ClampBodyBySize = false }
	off := map[string]func(*heuristic.Config){
		"judged-7b5279b7-1257-s0": body,
		"judged-8a0076f9-1085-s3": body,
	}
	ctx := context.Background()
	found := 0
	for _, p := range loadStrength(t) {
		sw := off[p.ID]
		if sw == nil {
			continue
		}
		found++
		if r := Run(ctx, []Position{p}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		cfg := heuristic.DefaultConfig()
		sw(&cfg)
		if r := Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s: with its switch off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
	if found != len(off) {
		t.Errorf("found %d of %d positions in %s", found, len(off), strengthDir)
	}
}
