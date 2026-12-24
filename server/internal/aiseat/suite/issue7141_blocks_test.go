package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBlocks7141Positions pins #7141 on its hand-built positions:
// the bot's Gisela, Blade of Goldnight doubles its Hellkite's damage and
// halves the Broodmaster's (Config.BlockOwnDamageBonus), and Spirit
// tokens that die for free under Dictate of Erebos and Teysa gang up on
// Valgavoth (Config.BlockFreeGangKills), and Evolution Sage kills a 1/1
// Elenda rather than a Soldier token whose death grows her
// (Config.BlockSourceGrowth). Each is missed with its switch off.
func TestBlocks7141Positions(t *testing.T) {
	all := loadStrength(t)
	off := map[string]func(*heuristic.Config){
		"blocks3-gisela-broodmaster-s0": func(c *heuristic.Config) { c.BlockOwnDamageBonus = false },
		// #7723's BlockDeathSurplus fixes it too: both go off.
		"blocks3-dictate-gang-s0":  func(c *heuristic.Config) { c.BlockFreeGangKills, c.BlockDeathSurplus = false, false },
		"blocks3-elenda-growth-s0": func(c *heuristic.Config) { c.BlockSourceGrowth = false },
	}
	var positions []Position
	for _, p := range all {
		if _, ok := off[p.ID]; ok {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(off) {
		t.Fatalf("found %d of the %d #7141 positions in %s", len(positions), len(off), strengthDir)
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
	for _, p := range positions {
		cfg := heuristic.DefaultConfig()
		off[p.ID](&cfg)
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: passes with its switch off; the switch is not what fixes it", r.ID)
			}
		}
	}
}
