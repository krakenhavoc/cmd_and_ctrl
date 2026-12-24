package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBootsLeaveAnOffersMana pins #6770's judged26 window
// (Config.LaterActivationsKeepAnswer): after combat at 5 life, the last
// untapped land is An Offer You Can't Refuse's, and Swiftfoot Boots'
// equip is on offer again next turn. Without the switch the equip takes it.
func TestBootsLeaveAnOffersMana(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-53e54737-1781-s0" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6770 positions in %s", len(positions), strengthDir)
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
	cfg.LaterActivationsKeepAnswer = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
