package suite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestSyrKonradIsRemovedBeforeTheBogSetsHimOff pins #6767's
// Config.ExilesSetOffNoDeaths on judged-b172030a-1662-s1: at 1 life, the
// bot's own Bojuka Bog trigger is about to exile a Bloodghast from the
// graveyard of the seat with Syr Konrad, the Grim. Utter End at Konrad was
// refused for a death drain an exile does not set off. (AnswerGraveyardKill
// raises Konrad's price, but the position passes without it; its own tests
// are in heuristic/stack_graveyard_kill_test.go.)
func TestSyrKonradIsRemovedBeforeTheBogSetsHimOff(t *testing.T) {
	p, err := LoadFile(filepath.Join(strengthDir, "judged-b172030a-1662-s1.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{p}, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.ExilesSetOffNoDeaths = false
	for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with ExilesSetOffNoDeaths off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}
