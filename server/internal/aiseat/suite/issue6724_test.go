package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestZiatoraFlingsTheDragonNotJegantha pins #6724's Ziatora window
// (Config.PayoffManaEngines): at its end step, with a seat at 2, the bot
// sacrifices Lurking Green Dragon (a 4/4 that cannot attack seat1) for
// the 4 damage, not Jegantha, which makes five mana a turn. The frozen
// view's Ziatora row carries #6984's sacrifice-payoff declaration, as a
// live view does. Without the switch the tapped Jegantha read as the
// cheaper body.
func TestZiatoraFlingsTheDragonNotJegantha(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == "judged-2a7bade5-1417-s0" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6724 positions in %s", len(positions), strengthDir)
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
	cfg.PayoffManaEngines = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
