package heuristic

import (
	"context"
	"strings"
	"testing"
)

// chosen_type_sweep_internal_test.go: #8272's window (bot129's seed
// 12901000, round 10, dimir-ninjas at 14 life) under #9123's
// ChosenTypeSweepPricesPick. Read as Partial, Kindred Dominance killed
// nobody for sweepDrainLoss (a half share is no death), and it was
// +65.77. Read at the type the bot names, it destroys all fourteen
// creatures of the seat with Cauldron of Essence ("Whenever a creature you
// control dies, each opponent loses 1 life"), which is the bot's whole
// life, so the cast is refused.
func TestKindredDominanceCountsTheDrainsOfTheDeathsItCauses(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot129-kindred-dominance.json.gz")
	price := func(on bool) (float64, string) {
		t.Helper()
		cfg := DefaultConfig()
		cfg.ChosenTypeSweepPricesPick = on
		for _, c := range NewWithConfig(cfg).Rank(context.Background(), in) {
			if in.Moves[c.Index].Label == "Cast Kindred Dominance" {
				return c.Value, c.Reason
			}
		}
		t.Fatal("no Kindred Dominance cast in the window")
		return 0, ""
	}
	if v, _ := price(false); v <= 0 {
		t.Fatalf("switch off: the Dominance is %+.2f; the test no longer shows the difference", v)
	}
	if v, why := price(true); v > 0 || !strings.Contains(why, "death drains") {
		t.Errorf("the Dominance is %+.2f (%s); want it refused for Cauldron of Essence's drains", v, why)
	}
}
