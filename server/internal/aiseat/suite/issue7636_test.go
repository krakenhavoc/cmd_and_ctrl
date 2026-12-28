package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestBlocks7636Positions pins #7636: Wurmcoil Engine's own Wurms pay for
// its block (Config.BlockOwnDeathTokens), and Common Crook, whose death
// makes a Treasure, chumps before a next attack that kills
// (Config.BlockCashesCards). Each is missed with its switch off.
func TestBlocks7636Positions(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		// #9600's BlockLifelinkGain prices the 7 life the judge counted for
		// it (at 10 the bot is desperate): both go off.
		"judged-02de36a7-1645-s1": func(c *heuristic.Config) { c.BlockOwnDeathTokens, c.BlockLifelinkGain = false, false },
		// #8175's BlockChumpBeforeUntap chumps the Crook there too: both go off.
		"judged-ef9d7636-1151-s3": func(c *heuristic.Config) { c.BlockCashesCards, c.BlockChumpBeforeUntap = false, false },
	}
	seen := 0
	for _, p := range loadStrength(t) {
		tweak, ok := off[p.ID]
		if !ok {
			continue
		}
		seen++
		if r := decide7636(p, nil); r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		if r := decide7636(p, tweak); r.Outcome == OutcomeAgree {
			t.Errorf("%s: passes with its switch off; the switch is not what fixes it", r.ID)
		}
	}
	if seen != len(off) {
		t.Fatalf("found %d of the %d #7636 positions in %s", seen, len(off), strengthDir)
	}
}

func decide7636(p Position, tweak func(*heuristic.Config)) Result {
	cfg := heuristic.DefaultConfig()
	if tweak != nil {
		tweak(&cfg)
	}
	return Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
}
