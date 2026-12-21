package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestResonatorCopiesHakbalsExplore pins #6809's last Strionic Resonator
// window (Config.PriceCopiedTeamCounters): Hakbal of the Surging Soul's
// combat trigger is on the stack with two Islands open and the
// Resonator untapped, and Hakbal's row now declares a +1/+1 counter on
// each Merfolk, so the copy is made. Without the switch the row's
// purpose prices nothing and the bot passes.
func TestResonatorCopiesHakbalsExplore(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == "judged-5316555a-1023-s1" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6809 positions in %s", len(positions), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceCopiedTeamCounters = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
