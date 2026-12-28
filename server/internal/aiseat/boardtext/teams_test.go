package boardtext_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/boardtext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9630: at a table with teams each seat's line says its team, whether it
// is the reader's teammate, and who is an emperor (ADR 0248 §2, 0250 §2).
func TestRenderSaysWhichSeatsAreTeammates(t *testing.T) {
	names := []string{"Ann", "Bo", "Cy", "Di", "Ed", "Flo"}
	table := func(teamSize, teams int) *protocol.GameView {
		v := &protocol.GameView{State: "active", Turn: protocol.TurnView{Seq: 5, Number: 3, Step: "upkeep"}}
		for i := range teamSize * teams {
			v.Seats = append(v.Seats, protocol.PlayerView{ID: names[i], Name: names[i], Seat: i, Life: 30, Team: i/teamSize + 1})
		}
		return v
	}
	check := func(name string, v *protocol.GameView, me string, want ...string) {
		t.Helper()
		got := boardtext.Render(v, me, boardtext.Options{Detail: true})
		for _, w := range want {
			if !strings.Contains(got, "\n"+w) {
				t.Errorf("%s: missing %q in\n%s", name, w, got)
			}
		}
	}

	giants := table(2, 2)
	check("Two-Headed Giant", giants, "Bo", "Bo (YOU) [team 1] — 30 life", "Ann [team 1, your teammate] — 30 life",
		"Cy [team 2] — 30 life", "Di [team 2] — 30 life")
	check("a spectator", giants, "", "Ann [team 1] — 30 life", "Bo [team 1] — 30 life")

	emperor := table(3, 2)
	emperor.Seats[1].Emperor, emperor.Seats[4].Emperor = true, true
	emperor.Seats[2].Eliminated = true
	check("Emperor", emperor, "Ann", "Ann (YOU) [team 1] — 30 life", "Bo [team 1, your teammate, emperor] — 30 life",
		"Cy [team 1, your teammate] — ELIMINATED", "Ed [team 2, emperor] — 30 life", "Flo [team 2] — 30 life")

	// A Star table has no teams: every other player is an opponent, an
	// ally included (ADR 0252 §2). It reads as a free-for-all table does.
	star := table(5, 1)
	for i := range star.Seats {
		star.Seats[i].Team = 0
		star.Seats[i].StarEnemies = []string{names[(i+2)%5], names[(i+3)%5]}
	}
	check("Star", star, "Ann", "Ann (YOU) — 30 life", "Bo — 30 life", "Cy — 30 life")
}
