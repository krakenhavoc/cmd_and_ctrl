package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ADR 0231 slice 2b (#10028): the engine now seats an Archenemy table's
// teams, so its wire carries PlayerView.Team. Those teams share no life
// and no turns: tableTeams reads them as teams, never as Two-Headed
// Giant's shared ones, whichever way the ArchenemyTeam switch is set.
func TestArchenemyWireTeamsShareNothing(t *testing.T) {
	v := &protocol.GameView{Seats: []protocol.PlayerView{
		{ID: "a", Team: 1}, {ID: "b", Team: 2}, {ID: "c", Team: 2}, {ID: "d", Team: 2},
	}}
	v.Archenemy = &protocol.ArchenemyView{Archenemy: "a"}
	for _, on := range []bool{true, false} {
		teams, shared := tableTeams(v, on)
		if shared {
			t.Errorf("switch %v: an Archenemy table's teams read as shared", on)
		}
		if teams["b"] != teams["c"] || teams["a"] == teams["b"] {
			t.Errorf("switch %v: teams %v", on, teams)
		}
	}
	v.Archenemy = nil
	if _, shared := tableTeams(v, false); !shared {
		t.Error("a Two-Headed Giant wire's teams no longer read as shared")
	}
}
