package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestCommanderKeepsItsTrack8551 pins judged97's 9700103 round-7 window
// (#8551), replayed on develop: Aurelia, the Law Above can hit heuristic2
// (22 life, 4 of her damage) or heuristic3 (37 life, none), and nothing at
// either can block her. With Config.CommanderTrackFocus she hits
// heuristic2; off, she follows the table's focus to heuristic3, as develop
// did.
func TestCommanderKeepsItsTrack8551(t *testing.T) {
	const id = "judged-ddfd978a-1438-s0"
	run := func(cfg heuristic.Config) Result {
		return Run(t.Context(), []Position{issue7652Position(t, id)}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	}
	if r := run(heuristic.DefaultConfig()); r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %s (%s), want Aurelia at heuristic2", r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.CommanderTrackFocus = false
	if r := run(cfg); r.Outcome != OutcomeRejectHit {
		t.Errorf("with the switch off the heuristic chose %s (%s), not heuristic3; the switch is not what fixes it", r.Label, r.Reason)
	}
}
