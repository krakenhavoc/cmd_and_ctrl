package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBiteDownTakesTheAdelineThatMakesTheSwingLethal pins #6660's
// Adeline window (Config.CommanderSwingLethal): two seats left, the bot
// on 32 with three blockers, the opponent's 19/4 Adeline beside fifteen
// Humans. Her seat's next swing puts 29 through without her and 32 with
// her and the Human her trigger makes, so removing her is not capped at
// her tax, and Bite Down kills her before Verdurous Gearhulk is cast.
// The frozen view's Adeline row carries #6659's you_attack declaration,
// as a live view does, and its Bite Down carries #6700's bites
// declaration, as a live view does since #6929. Each of the two prices
// alone makes the bite (Bite Down at +8.04 with the switch off, +17.05
// with PriceBites off, over Avenger of Zendikar's +6.40); with both off a
// creature is cast instead.
func TestBiteDownTakesTheAdelineThatMakesTheSwingLethal(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == "judged-c3ad5edc-1189-s2" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6660 positions in %s", len(positions), strengthDir)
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
	cfg.CommanderSwingLethal = false
	cfg.PriceBites = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with CommanderSwingLethal and PriceBites off it still agrees; they are not what fixes it", r.ID)
		}
	}
}
