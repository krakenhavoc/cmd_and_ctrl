package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestSkydiverChumpsTheUrDragonNow pins #6791's judged33 window
// (Config.BlockChumpNow): on 40 facing 27, Thieving Skydiver would have to
// chump the next swing for 4, so it chumps The Ur-Dragon now for 10.
func TestSkydiverChumpsTheUrDragonNow(t *testing.T) {
	positions := loadIDs(t, "judged-ff7f3bc2-1933-s3")
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if r := Run(ctx, positions, cur, RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q", r.Label)
	}
	cfg := heuristic.DefaultConfig()
	cfg.BlockChumpNow = false
	if r := Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Error("with the switch off it still chumps; the switch is not what fixes it")
	}
}
