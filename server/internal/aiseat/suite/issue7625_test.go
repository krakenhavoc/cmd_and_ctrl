package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestMerenLeavesLilianasTarget pins #7625 on a real window: with one
// experience counter Meren returns Warren Soultrader to hand and leaves
// Ghalta for the −3 of Liliana, Death's Majesty. The window predates that
// row's declaration, so its frozen view was given what the catalog declares
// today.
func TestMerenLeavesLilianasTarget(t *testing.T) {
	ps := loadIDs(t, "judged-401bbda2-1038-s2")
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.KeepBoardReanimationTarget = on
		r := Run(context.Background(), ps, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		t.Logf("switch %v: %q (%s)", on, r.Label, r.Reason)
		if (r.Outcome == OutcomeAgree) != on {
			t.Errorf("switch %v: chose %q", on, r.Label)
		}
	}
}
