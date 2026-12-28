package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestBlocks7141Positions pins #7141 on its hand-built and judged positions:
// the bot's Gisela, Blade of Goldnight doubles its Hellkite's damage and
// halves the Broodmaster's (Config.BlockOwnDamageBonus), and Spirit
// tokens that die for free under Dictate of Erebos and Teysa gang up on
// Valgavoth (Config.BlockFreeGangKills), and Evolution Sage kills a 1/1
// Elenda rather than a Soldier token whose death grows her
// (Config.BlockSourceGrowth). The judged windows are what a death in a
// block pays on either side (Config.BlockLossPaysBack,
// Config.BlockKillPaysBack) and a survivor before a chump
// (Config.BlockSurvivorOverChump). Each is missed with its switch off.
func TestBlocks7141Positions(t *testing.T) {
	all := loadStrength(t)
	lossFlat := func(c *heuristic.Config) { c.BlockLossPaysBack = false }
	tokensFlat := func(c *heuristic.Config) { c.BlockOwnDeathTokens = false }
	killFlat := func(c *heuristic.Config) { c.BlockKillPaysBack = false }
	chumpFirst := func(c *heuristic.Config) { c.BlockSurvivorOverChump = false }
	off := map[string]func(*heuristic.Config){
		"blocks3-gisela-broodmaster-s0": func(c *heuristic.Config) { c.BlockOwnDamageBonus = false },
		// #7723's BlockDeathSurplus fixes it too: both go off.
		"blocks3-dictate-gang-s0":  func(c *heuristic.Config) { c.BlockFreeGangKills, c.BlockDeathSurplus = false, false },
		"blocks3-elenda-growth-s0": func(c *heuristic.Config) { c.BlockSourceGrowth = false },
		"judged-62ad45d8-1003-s0":  lossFlat,
		// #8175's BlockChumpBeforeUntap chumps Brawn there too: both go off.
		"judged-65bef702-1104-s3": func(c *heuristic.Config) { c.BlockLossPaysBack, c.BlockChumpBeforeUntap = false, false },
		// #9600's BlockLifelinkGain prices Wurmcoil's 7 life too: both go off.
		"judged-02de36a7-1645-s1": func(c *heuristic.Config) { tokensFlat(c); c.BlockLifelinkGain = false },
		// Clavileño's grant declares its token, which that switch prices.
		"judged-9cefac22-1270-s3": func(c *heuristic.Config) { c.BlockPricesDeathTokens = false },
		"judged-204aadcf-2078-s3": killFlat,
		"judged-1e56464e-1816-s0": chumpFirst,
		"judged-0ca9eb6f-2096-s0": chumpFirst,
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
