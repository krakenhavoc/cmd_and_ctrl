package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// issue7449_test.go pins judged43's two Foray of Orcs windows
// (Config.PricePickDamage): a 2/2 Orc Army's damage goes at the creature
// it kills. Each frozen view's prompt carries the 2, as a live one does.
func TestForayOfOrcsKillsWhatItsArmyCan(t *testing.T) {
	ps := loadIDs(t, "judged-53f50caf-1389-s3", "judged-1bc0890e-652-s1")
	ctx := context.Background()
	for _, r := range Run(ctx, ps, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.PricePickDamage = false
	for _, r := range Run(ctx, ps, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
	if heuristic.BaselineConfig().PricePickDamage {
		t.Error("want PricePickDamage off in BaselineConfig")
	}
}
