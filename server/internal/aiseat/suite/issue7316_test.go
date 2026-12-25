package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// issue7316Positions are #7316's combat damage divisions: Meren of Clan
// Nel Toth over Warren Soultrader (seed 681309 turn 16), and a 13/15
// Mirko, Obsessive Theorist over Scrap Trawler and a Zombie token (seed
// 681702 turn 13).
var issue7316Positions = map[string]bool{
	"judged-54a793ea-2392-s2": true,
	"judged-41d8b2be-2253-s3": true,
}

// TestCombatDamageKillsTheCommander pins #7316
// (Config.CommanderKillByRecast): each position is answered as judged with
// the switch and missed without it.
func TestCombatDamageKillsTheCommander(t *testing.T) {
	var positions []Position
	for _, p := range loadStrength(t) {
		if issue7316Positions[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(issue7316Positions) {
		t.Fatalf("found %d of the %d #7316 positions in %s", len(positions), len(issue7316Positions), strengthDir)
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
	cfg.CommanderKillByRecast = false
	// #8195's CommanderCapCounters prices the same lost counters.
	cfg.CommanderCapCounters = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; it is not what fixes it", r.ID)
		}
	}
}
