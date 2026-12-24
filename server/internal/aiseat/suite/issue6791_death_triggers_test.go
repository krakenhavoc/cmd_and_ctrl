package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestDn9027SeesTheDeathTriggers pins #6791's window Dn-9027 to
// Config.BlockDeathTriggers alone: with Config.BlockNextAttack off, the
// first-strike death of Edgar Markov's chump and Cordial Vampire's
// counters are what tell the bot 53 life does not survive the combat
// comfortably, and it keeps chumping.
func TestDn9027SeesTheDeathTriggers(t *testing.T) {
	positions := loadIDs(t, "judged-422b22be-2040-s3")
	ctx := context.Background()
	cfg := heuristic.DefaultConfig()
	cfg.BlockNextAttack = false
	if r := Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("counting the death triggers it chose %q", r.Label)
	}
	cfg.BlockDeathTriggers = false
	cfg.BlockEarlyGrowth = false // #7601 (#7477) reads the same first-strike growth
	if r := Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Error("with both switches off it still chumps; the trigger count is not what fixes it")
	}
}
