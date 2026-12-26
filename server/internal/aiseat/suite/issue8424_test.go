package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestKeptBareModeDaredevilPosition pins judged44's
// judged-6c41bead-485-s1 for #8424. With Config.KeepAnswersReadBareModes
// Abrade's artifact mode at an opponent's Sol Ring is kept, and the
// window used to fall to Dire Fleet Daredevil, whose trigger had no
// instant or sorcery to take. Config.ChargeIdleGraveyardCasts prices
// that trigger as idle, so the bot casts Embrace the Unknown instead.
// With the keep on and the charge off it misses.
func TestKeptBareModeDaredevilPosition(t *testing.T) {
	const id = "judged-6c41bead-485-s1"
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("%s is not in %s", id, strengthDir)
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
	cfg := heuristic.DefaultConfig()
	cfg.ChargeIdleGraveyardCasts = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with ChargeIdleGraveyardCasts off; the charge is not what keeps it passing", r.ID)
		}
	}
}
