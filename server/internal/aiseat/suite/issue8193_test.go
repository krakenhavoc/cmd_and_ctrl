package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestFoodKeptAsFuel8193 is judged76's Insatiable Frugivore turn (seed
// 7676107, round 7). At 34 life with two idle Forests, the bot ate a Food
// for 3 life while the Frugivore's "{3}{B}, Sacrifice X Foods" pump listed
// both Foods (judged-44203ade-1183-s2). Today's heuristic passes; with
// FoodKeptAsFuel off it eats the Food, as in the game.
func TestFoodKeptAsFuel8193(t *testing.T) {
	byID := map[string]Position{}
	for _, p := range loadStrength(t) {
		byID[p.ID] = p
	}
	const id = "judged-44203ade-1183-s2"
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
	off.FoodKeptAsFuel = false
	for _, r := range Run(ctx, []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with FoodKeptAsFuel off it still chose %q (%s)", id, r.Label, r.Reason)
		}
	}
}
