package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// issue7720Positions are minus loyalty abilities that left the walker on 1
// or 2 next to attackers that could finish it: #7720's Grist −2 and Ugin
// −3 at Erdwal Illuminator, and #3615's Garruk −3 and Ugin −3 at Kessig
// Flamebreather.
var issue7720Positions = map[string]bool{
	"judged-4781eba2-1292-s1": true,
	"judged-3c0bc43a-729-s1":  true,
	"judged-5cde1f2c-950-s0":  true,
	"judged-5acc2951-945-s0":  true,
}

// TestMinusAbilityKeepsTheWalkerOutOfReach pins Config.PriceExposedLoyalty
// (#7720): each position is answered as judged with the switch and missed
// without it.
func TestMinusAbilityKeepsTheWalkerOutOfReach(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if issue7720Positions[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(issue7720Positions) {
		t.Fatalf("found %d of the %d positions in %s", len(positions), len(issue7720Positions), strengthDir)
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
	cfg.PriceExposedLoyalty = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
