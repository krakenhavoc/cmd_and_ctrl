package suite

import (
	"context"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// checkRaceDefender runs the positions in ids: today's heuristic passes
// each, and off, the default config with a switch turned off, misses it.
func checkRaceDefender(t *testing.T, ids []string, off func(*heuristic.Config)) {
	t.Helper()
	var positions []Position
	for _, p := range loadStrength(t) {
		if slices.Contains(ids, p.ID) {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(ids) {
		t.Fatalf("found %d of the positions %v in %s", len(positions), ids, strengthDir)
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
	off(&cfg)
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees (%q, %s); the switch is not what fixes it", r.ID, r.Label, r.Reason)
		}
	}
}

// TestCommanderStaysOutOfTheCheaperKiller pins #7544's windows: the bot's
// commander attacked into a block that kills it for a cheaper creature, on
// an attrition line that counted no such block or took the recast for no
// loss. Olivia into a 1/1 deathtoucher and Kaust into a 2/2 token need both
// switches; Olivia into a Dragon Elemental that lives needs only the
// commander's price.
func TestCommanderStaysOutOfTheCheaperKiller(t *testing.T) {
	seen := []string{"bad-attack-14aeb223-1353-s0", "bad-attack-20d91013-1829-s3"}
	t.Run("the defender trades", func(t *testing.T) {
		checkRaceDefender(t, seen, func(c *heuristic.Config) { c.RaceDefenderTrades = false })
	})
	t.Run("the commander counts", func(t *testing.T) {
		checkRaceDefender(t, append(seen, "bad-attack-3a3ed976-1736-s0"), func(c *heuristic.Config) { c.AttritionPricesCommander = false })
	})
}

// TestAttritionGoesOnWithoutTheCommander: in the Dragon Elemental window
// the line that lost Olivia is refused, and the search finds one with her
// home, so the bot still attacks.
func TestAttritionGoesOnWithoutTheCommander(t *testing.T) {
	for _, p := range loadStrength(t) {
		if p.ID != "bad-attack-3a3ed976-1736-s0" {
			continue
		}
		r := Run(context.Background(), []Position{p}, heuristic.New(), RunOptions{}).Results[0]
		if r.Label != "Attack heuristic33 with Orochi Soul-Reaver" {
			t.Errorf("chose %q (%s), want Orochi Soul-Reaver to attack", r.Label, r.Reason)
		}
		return
	}
	t.Fatal("position not found")
}
