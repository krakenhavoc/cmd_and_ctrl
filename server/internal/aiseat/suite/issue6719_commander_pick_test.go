package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// issue6719PickPositions are #6719's triggers that passed over an opposing
// commander: Bronzebeak Foragers at H.E.R.B.I.E. and Grasp of Fate at
// Ugin's Mastery, both over Mirko, and a second Lamentation trigger at
// Cankerbloom over a 7/7 Olivia.
var issue6719PickPositions = map[string]bool{
	"judged-8e917e32-1261-s3": true,
	"judged-959419c4-2704-s3": true,
	"judged-856e1482-1591-s3": true,
}

// TestATriggerTakesTheCommander pins Config.CommanderPickByRecast (#6719):
// each position is answered as judged with the switch and missed without it.
func TestATriggerTakesTheCommander(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if issue6719PickPositions[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(issue6719PickPositions) {
		t.Fatalf("found %d of the %d positions in %s", len(positions), len(issue6719PickPositions), strengthDir)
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
	cfg.CommanderPickByRecast = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
