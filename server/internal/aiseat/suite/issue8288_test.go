package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestColorlessDiscountGoesFirst8288 is judged80's Ugin, the Ineffable
// (seed 8080303, round 7, precombat main; judged-3237fc59-1264-s1): eight
// mana and a land drop, Ugin, Thran Dynamo and Deepfathom Skulker in hand.
// Ugin's declared colorless discount makes Dynamo {2} and Skulker {3}, so
// today's heuristic casts Ugin first. With PlanCostCuts off the plan pays
// every member at today's price and casts Dynamo first, as develop did.
func TestColorlessDiscountGoesFirst8288(t *testing.T) {
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	const id = "judged-3237fc59-1264-s1"
	pos, ok := byID[id]
	if !ok {
		t.Fatalf("%s is not in %s", id, strengthDir)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, []Position{pos}, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", id, r.Label, r.Reason)
		}
	}
	off := heuristic.DefaultConfig()
	off.PlanCostCuts = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with PlanCostCuts off it still chose %q (%s)", id, r.Label, r.Reason)
		}
	}
}
