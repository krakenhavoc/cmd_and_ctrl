package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestAnEdictTakesWurmcoilOverItsPayoff pins #8527's two Dictate of
// Erebos windows (seeds 19200000 and 19200002): Wurmcoil Engine's death
// makes two 3/3 Wurms and fires the same death payoff the bot would
// otherwise give up (Falkenrath Noble, Vindictive Vampire). Credited at
// the flat DeathPayoff, Wurmcoil cost its whole body and the payoff went;
// with Config.DiesTokensCredit the Wurms are credited and Wurmcoil goes.
func TestAnEdictTakesWurmcoilOverItsPayoff(t *testing.T) {
	positions := loadIDs(t, "judged-76e80e8a-2453-s0", "judged-20386c99-2524-s2")
	ctx := context.Background()
	for _, r := range Run(ctx, positions, heuristic.New(), RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.DiesTokensCredit = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with DiesTokensCredit off it still passes; the switch is not what fixes it", r.ID)
		}
	}
}
