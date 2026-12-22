package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestTron7249Positions pins #7249 on its two judged windows: Sylvan
// Scrying takes the Urza's land that completes Tron (the Tower beside a
// Mine and a Power-Plant, the Mine beside a Tower and a Power-Plant)
// over Sunken Hollow and Command Tower, reading the option's
// produces_now (Config.ReadComputedMana). Each is missed with the
// switch off.
func TestTron7249Positions(t *testing.T) {
	want := map[string]bool{"judged-888d4a29-2981-s2": true, "judged-69625d51-1751-s3": true}
	var positions []Position
	for _, p := range loadStrength(t) {
		if want[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(want) {
		t.Fatalf("found %d of the %d #7249 positions in %s", len(positions), len(want), strengthDir)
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
	cfg.ReadComputedMana = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with ReadComputedMana off; the switch is not what fixes it", r.ID)
		}
	}
}
