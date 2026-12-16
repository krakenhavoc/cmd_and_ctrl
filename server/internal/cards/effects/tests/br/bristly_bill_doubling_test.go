package testsbr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6595: Bristly Bill's {3}{G}{G} row declares that it doubles the
// +1/+1 counters on each creature its controller controls.
func TestBristlyBillDeclaresItsCounterDoubling(t *testing.T) {
	n := 0
	for _, r := range game.AbilityRowsOf(game.Card{OracleID: "d3b2d8a2-d3bc-448c-9cf6-6bead6010c28"}) {
		if r.Kind == game.AbilityRowActivated && r.Purpose.DoublesTeamCounters {
			n++
		}
	}
	if n != 1 {
		t.Errorf("Bristly Bill: %d activated rows declare doubles_team_counters, want 1", n)
	}
}
