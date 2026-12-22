package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestCarmensGainKeepsTeysa pins #6724's judged21 window
// (Config.DrainCountsSacrificeGain): heuristic1 is on 2 with Carmen,
// Cruel Skymarcher, who gains 1 for each permanent a player sacrifices.
// Bastion of Remembrance doubled by Teysa drains 2 a death, so each
// sacrifice nets 1. The bot casts Carrion Feeder to sacrifice it with
// Teysa still out, as the judge did. The frozen view's Carmen row
// carries its `opponent_sacrifice` declaration, as a live view does.
// Without the switch the drain count reads Teysa's own death as the kill
// and sacrifices her, which leaves the seat on 1 with the doubler gone.
func TestCarmensGainKeepsTeysa(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == "judged-521bde34-1496-s3" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6724 positions in %s", len(positions), strengthDir)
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
	cfg.DrainCountsSacrificeGain = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
