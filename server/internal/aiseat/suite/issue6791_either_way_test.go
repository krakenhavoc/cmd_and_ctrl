package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestCeratopsChumpsWhenDeadEitherWay pins #6791's last block window
// (Config.BlockDeadEitherWay, owner decision 2026-12-22): on 25 life the
// next swing kills whether Shifting Ceratops chumps Tireless Tracker's 15
// or stays home, so it chumps.
func TestCeratopsChumpsWhenDeadEitherWay(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-96678cbd-1268-s1" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d positions in %s, want 1", len(positions), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if r := Run(ctx, positions, cur, RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q", r.Label)
	}
	cfg := heuristic.DefaultConfig()
	cfg.BlockDeadEitherWay = false
	if r := Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Error("with the switch off it still chumps; the switch is not what fixes it")
	}
}
