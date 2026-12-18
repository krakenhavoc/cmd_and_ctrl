package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// issue6895Positions are #6895's windows from #3615's round 11 judged
// study: a trigger's help among the bot's own creatures (Summon: Ixion's
// last +1/+1 counters, Earthbender Ascension's counter and trample,
// Singer of Swift Rivers' shield counter), each given to the first
// creature listed.
var issue6895Positions = map[string]bool{
	"judged-3a8dc282-873-s3":  true,
	"judged-84ffaaad-2469-s1": true,
	"judged-96678cbd-766-s3":  true,
}

// TestOwnPickGoesWhereItAdds pins #6895 (Config.PriceOwnPickGain): each
// position is answered as judged with the switch and missed without it.
func TestOwnPickGoesWhereItAdds(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if issue6895Positions[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(issue6895Positions) {
		t.Fatalf("found %d of the %d #6895 positions in %s", len(positions), len(issue6895Positions), strengthDir)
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
	cfg.PriceOwnPickGain = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with PriceOwnPickGain off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
