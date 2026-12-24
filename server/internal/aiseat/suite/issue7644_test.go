package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestAttackersKeepTheirJobsAtHome pins #7644 (Config.AttackKeepsHomeJobs)
// on the real windows: Zinnia guards a 2-loyalty Jace, and a Pest is the
// only blocker for an infect creature at 5 poison. Each is missed with the
// switch off.
func TestAttackersKeepTheirJobsAtHome(t *testing.T) {
	for _, p := range loadIDs(t, "judged-dc1b6652-854-s1", "judged-4549bac8-1740-s3") {
		for _, on := range []bool{true, false} {
			cfg := heuristic.DefaultConfig()
			cfg.AttackKeepsHomeJobs = on
			r := Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
			if (r.Outcome == OutcomeAgree) != on {
				t.Errorf("%s: switch %v: chose %q", p.ID, on, r.Label)
			}
		}
	}
}
