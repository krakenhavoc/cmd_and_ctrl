package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestATapCostPaysForTheBlockersItTaps pins #6791 (Config.TapKeepsBlockers)
// on #3615's round-11 judged window judged-f3367ff6-2223-s0 (Ds-9009): at
// 10 life, in the beginning of combat, Captivating Vampire tapped all
// five of the bot's Vampires to steal a creature, against an opponent
// with ten power on the board. The taps give up the attack and every
// blocker, so the bot passes.
func TestATapCostPaysForTheBlockersItTaps(t *testing.T) {
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == "judged-f3367ff6-2223-s0" {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d #6791 tap positions in %s; want 1", len(positions), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q; tapping five Vampires leaves it dead to the crack-back", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.TapKeepsBlockers = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with TapKeepsBlockers off the bot still passes; the switch is not what fixes it", r.ID)
		}
	}
}
