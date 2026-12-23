package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestCommanderStaysOutOfACheaperKiller pins #7544 on its two windows
// from the bot34 commander audit (precon tables, four heuristic seats,
// `--rotate --lockstep --block-grace 0`):
//
//   - bad-attack-5fd178dd-1353-s0 (otc 7610000 A, round 7): Olivia,
//     Opulent Outlaw, the bot's 5/5 flying commander, into a seat with an
//     untapped Tower Winder (1/1 reach, deathtouch). The race's defender
//     never traded (Config.RaceDefenderTrades), so the attrition line
//     counted no block.
//   - bad-attack-da6277cd-1736-s0 (otc 7610006 A, round 11): Olivia into
//     a Dragon Elemental that blocks and lives, which the attrition line
//     took as "1 of mine (1 cast again) for 1 of theirs"
//     (Config.AttritionKeepsCommander).
//
// Today's heuristic keeps Olivia out of both; with both switches off it
// sends her, as it did in the games.
func TestCommanderStaysOutOfACheaperKiller(t *testing.T) {
	all := loadStrength(t)
	want := map[string]bool{"bad-attack-5fd178dd-1353-s0": true, "bad-attack-da6277cd-1736-s0": true}
	var positions []Position
	for _, p := range all {
		if want[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(want) {
		t.Fatalf("found %d of the %d #7544 positions in %s", len(positions), len(want), strengthDir)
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
	cfg.RaceDefenderTrades = false
	cfg.AttritionKeepsCommander = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome != OutcomeRejectHit {
			t.Errorf("%s: with both switches off chose %q (%s); want Olivia sent, as in the game", r.ID, r.Label, r.Reason)
		}
	}
	cfg = heuristic.DefaultConfig()
	cfg.AttritionKeepsCommander = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome != OutcomeRejectHit {
			t.Errorf("%s: with AttritionKeepsCommander off chose %q (%s); want Olivia sent: the trade alone passes as a recast", r.ID, r.Label, r.Reason)
		}
	}
}
