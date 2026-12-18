package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// issue6901Positions are #6901's choice windows: lethal damage on a
// Vampire token over Legion Lieutenant (seed 24301 round 12), a Treasure
// over a Food at 8 life under Sheoldred (seed 24003 round 11), and a
// Mountain over Solemn Simulacrum for Korvold (seed 24102 round 10).
var issue6901Positions = map[string]bool{
	"judged-84351bed-1779-s1": true,
	"judged-2b2f7add-2178-s0": true,
	"judged-ad052ef7-1306-s1": true,
}

// TestChoicesPriceWhatTheyDo pins #6901 (Config.SacrificeDiesCredit,
// DamageByKills, FoodByLife): each position is
// answered as judged with the switches and missed without them.
func TestChoicesPriceWhatTheyDo(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if issue6901Positions[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(issue6901Positions) {
		t.Fatalf("found %d of the %d #6901 positions in %s", len(positions), len(issue6901Positions), strengthDir)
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
	cfg.SacrificeDiesCredit = false
	cfg.DamageByKills = false
	cfg.FoodByLife = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switches off it still agrees; they are not what fixes it", r.ID)
		}
	}
}
