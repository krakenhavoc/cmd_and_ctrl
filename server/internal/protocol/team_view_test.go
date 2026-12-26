package protocol

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// team_view_test.go: the wire half of the team seam (ADR 0248 §6).

func twoHeadedGiantForView(t *testing.T) (*game.Game, []string) {
	t.Helper()
	g := game.NewGame()
	var ids []string
	for i := range 4 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i+1), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d", j+1), uuid.Nil))
		}
		p, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck)
		if err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
		ids = append(ids, p.ID.String())
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g, ids
}

// CR 810.4, 805.4a: the teams, their shared totals and the active team
// are on every viewer's wire.
func TestTeamsAreOnTheWire(t *testing.T) {
	g, ids := twoHeadedGiantForView(t)
	v := ViewOfGameFor(g, ids[2])
	if len(v.Teams) != 2 || v.Teams[0].Life != 30 || len(v.Teams[1].Players) != 2 || v.Teams[1].Players[0] != ids[2] {
		t.Fatalf("teams %+v", v.Teams)
	}
	if v.Turn.ActiveTeam != 1 {
		t.Errorf("active_team %d, want 1", v.Turn.ActiveTeam)
	}
	for i, s := range v.Seats {
		if s.Team != i/2+1 || s.Life != 30 {
			t.Errorf("seat %d: team %d life %d", i, s.Team, s.Life)
		}
	}
	if !v.Settings.TwoHeadedGiant {
		t.Error("settings.two_headed_giant is off on the wire")
	}
	ffa := ViewOfGame(game.NewGame())
	if ffa.Teams != nil || ffa.Turn.ActiveTeam != 0 {
		t.Error("a table without teams carries team fields")
	}
}

// CR 810.5: teammates may review each other's hands; the other team may
// not.
func TestTeammateSeesTheHand(t *testing.T) {
	g, ids := twoHeadedGiantForView(t)
	known := func(viewer string, seat int) int {
		v := ViewOfGameFor(g, viewer)
		n := 0
		for _, c := range v.Seats[seat].Hand.Cards {
			if c.Name != "" {
				n++
			}
		}
		return n
	}
	if n := known(ids[1], 0); n == 0 {
		t.Error("seat 1 sees none of its teammate's hand")
	}
	if n := known(ids[2], 0); n != 0 {
		t.Errorf("seat 2 sees %d cards of an opponent's hand", n)
	}
}
