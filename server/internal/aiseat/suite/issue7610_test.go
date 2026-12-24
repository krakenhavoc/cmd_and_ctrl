package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestABeastIsNotSpentOnAProtectedDinosaur pins #7610's judged18 window
// (Config.CombatReadsPrevention): Temple Altisaur leaves 1 of a Beast's 4
// damage to Regal Behemoth, so the block kills nothing.
func TestABeastIsNotSpentOnAProtectedDinosaur(t *testing.T) {
	positions := loadIDs(t, "judged-433741be-995-s3")
	run := func(on bool) Result {
		cfg := heuristic.DefaultConfig()
		cfg.CombatReadsPrevention = on
		return Run(context.Background(), positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	}
	if r := run(true); r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
	}
	if run(false).Outcome == OutcomeAgree {
		t.Error("with the switch off it still declines; the switch is not what fixes it")
	}
}
