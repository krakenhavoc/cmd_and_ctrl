package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestCombatChoicesReadTheOpposingBoard pins #7641: each position is
// answered as judged today and missed without the switch that fixed it.
func TestCombatChoicesReadTheOpposingBoard(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		// Mother of Runes on an attacker at a mono-green seat.
		"judged-e073b258-1246-s1": func(c *heuristic.Config) { c.ProtectionReadsCombat = false },
		// Cathar Commando or Loyal Warhound, one damage to give.
		"judged-ab6922d2-1137-s1": func(c *heuristic.Config) { c.KillReadsAbilityThreat = false },
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	found := 0
	for _, p := range loadStrength(t) {
		edit := off[p.ID]
		if edit == nil {
			continue
		}
		found++
		if r := Run(ctx, []Position{p}, cur, RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
		cfg := heuristic.DefaultConfig()
		edit(&cfg)
		if r := Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
	if found != len(off) {
		t.Fatalf("found %d of the %d #7641 positions in %s", found, len(off), strengthDir)
	}
}
