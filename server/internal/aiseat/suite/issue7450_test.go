package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// issue7450_test.go pins judged43's Squall window
// (Config.AttacksAloneKill): Glamer Spinners alone, with Squall's double
// strike, kills a seat on 3 with no flier. The frozen view's Squall row
// carries its declaration, as a live view does.
func TestGlamerSpinnersAloneKillsUnderSquall(t *testing.T) {
	ps := loadIDs(t, "judged-1c9d2e24-1607-s1")
	ctx := context.Background()
	if r := Run(ctx, ps, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
	}
	cfg := heuristic.DefaultConfig()
	cfg.AttacksAloneKill = false
	if r := Run(ctx, ps, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
	}
	if heuristic.BaselineConfig().AttacksAloneKill {
		t.Error("want AttacksAloneKill off in BaselineConfig")
	}
}
