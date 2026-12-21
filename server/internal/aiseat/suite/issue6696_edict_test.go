package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestForceOfNegationAtGravePactPosition pins #6696's
// Config.PriceEdictEngines on judged-048b60bb-2057-s2 (round 9, turn 38):
// an opponent casts Grave Pact beside Dictate of Erebos and Teysa Karlov
// with twenty creatures to feed them, and the bot holds Force of Negation
// with Mana Drain to pitch. The frozen view's Grave Pact on the stack
// carries its triggered row (an edict for each death), as a live view
// does since #6696 sends the stack's ability rows. Today's heuristic
// counters it; with the switch off the enchantment is priced as a body
// and the bot passes, the judged miss.
func TestForceOfNegationAtGravePactPosition(t *testing.T) {
	const id = "judged-048b60bb-2057-s2"
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	var positions []Position
	for _, p := range all {
		if p.ID == id {
			positions = append(positions, p)
		}
	}
	if len(positions) != 1 {
		t.Fatalf("found %d positions named %s in %s", len(positions), id, strengthDir)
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
	cfg.PriceEdictEngines = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with PriceEdictEngines off it still agrees (%q); the switch is not what fixes it", r.ID, r.Label)
		}
	}
}
