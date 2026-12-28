package boardtext_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/boardtext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// A Two-Headed Giant team's turn is both teammates' (CR 805.4a, ADR 0248
// §7): the header names both, for this turn and the next, and each has a
// land drop to use (CR 805.4c). turn.active_team is sent at such a table
// alone, so any other table's header is as it was.
func TestRenderNamesBothActivePlayersOfATeam(t *testing.T) {
	next := 2
	v := &protocol.GameView{State: "active", Turn: protocol.TurnView{Seq: 5, Number: 3, Step: "precombat_main", ActiveTeam: 1, NextSeat: &next}}
	for i, name := range []string{"Ann", "Bo", "Cy", "Di"} {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: name, Name: name, Seat: i, Team: i/2 + 1, LandDropsPerTurn: 1})
	}
	opts := boardtext.Options{Detail: true}
	got := boardtext.Render(v, "Bo", opts)
	if want := "— active players: Ann, Bo (YOU) — priority: Ann — next turn: Cy, Di\n"; !strings.Contains(got, want) {
		t.Errorf("missing %q in\n%s", want, got)
	}
	if n := strings.Count(got, "land drops used 0 of 1"); n != 2 {
		t.Errorf("%d seats show a land drop, want the active team's 2:\n%s", n, got)
	}

	// Teams that take separate turns (Emperor, CR 809.4) send none.
	v.Turn.ActiveTeam = 0
	got = boardtext.Render(v, "Bo", opts)
	if want := "— active player: Ann — priority: Ann — next turn: Cy\n"; !strings.Contains(got, want) {
		t.Errorf("missing %q in\n%s", want, got)
	}
	if n := strings.Count(got, "land drops used 0 of 1"); n != 1 {
		t.Errorf("%d seats show a land drop, want 1:\n%s", n, got)
	}
}
