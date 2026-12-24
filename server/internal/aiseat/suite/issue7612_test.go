package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestLandWorth7612Positions pins #7612 (Config.PriceLandWorth) on its
// judged windows: a land taken by a search, a look at the top cards or a
// hideaway, and a mana source given up, by the colours the bot needs and
// what the land taps for. Each is missed with the switch off. An eighth,
// judged-69a7f8ae-611-s0 (Cactus Preserve), passes by its search option's
// produces_now alone.
func TestLandWorth7612Positions(t *testing.T) {
	want := map[string]bool{
		"judged-79e6a8b4-1785-s2": true, // Path to Exile: Mountain
		"judged-544f4de2-1304-s0": true, // Cultivate: Plains
		"judged-b07b72d9-545-s2":  true, // Sylvan Scrying: an untapped black source
		"judged-55282656-804-s0":  true, // Evercoat Ursine: a dual
		"judged-65b151ef-1535-s1": true, // Elvish Rejuvenator: Urza's Tower
		"judged-28468979-2258-s2": true, // Sylvan Scrying: Shrine of the Forsaken Gods
		"judged-3bf153ae-665-s1":  true, // Korvold: Forest
		"judged-bdeb1f2f-556-s0":  true, // an edict: Genesis Hydra, not Llanowar Elves
	}
	var positions []Position
	for _, p := range loadStrength(t) {
		if want[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(want) {
		t.Fatalf("found %d of the %d #7612 positions in %s", len(positions), len(want), strengthDir)
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceLandWorth = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with PriceLandWorth off; the switch is not what fixes it", r.ID)
		}
	}
}
