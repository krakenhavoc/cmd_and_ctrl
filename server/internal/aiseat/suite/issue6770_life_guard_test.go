package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestArcaneDenialIsHeldAtOneLife pins #6770's judged22 window
// (Config.CounterGuardsLife): at 1 life against Impact Tremors and
// Purphoros, the opponent's next creature kills the bot, so Arcane
// Denial's mana stays open over equipping Sword of the Squeak. Without
// the switch the counter's hold is its ordinary share and the equip
// spends the mana.
func TestArcaneDenialIsHeldAtOneLife(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-6bb72890-1725-s0" {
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
	cfg.CounterGuardsLife = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
