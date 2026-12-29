package protocol

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// archenemy_team_view_test.go: the wire half of ADR 0231 slice 2b
// (#10028). An Archenemy table's teams are on the wire (PlayerView.team),
// but they share no turns, no totals and no hands: CR 810.5's and 809.7's
// hand review is Two-Headed Giant's and Emperor's, not Archenemy's.
func TestArchenemyTeamIsOnTheWireButKeepsItsHands(t *testing.T) {
	g := game.NewGame()
	var ids []string
	var players []uuid.UUID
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
		players = append(players, p.ID)
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	g.InstallSchemeDeckForTest(players[0], nil)
	v := ViewOfGameFor(g, ids[1])
	for i, s := range v.Seats {
		want := game.ArchenemyOpponentsTeamID
		if i == 0 {
			want = game.ArchenemyTeamID
		}
		if s.Team != want {
			t.Errorf("seat %d: team %d, want %d", i, s.Team, want)
		}
	}
	if len(v.Teams) != 0 || v.Turn.ActiveTeam != 0 {
		t.Errorf("teams %v, active team %d: an Archenemy team shares no totals or turns", v.Teams, v.Turn.ActiveTeam)
	}
	if v.Archenemy == nil {
		t.Fatal("no archenemy on the wire")
	}
	for _, seat := range []int{2, 3} {
		for _, c := range v.Seats[seat].Hand.Cards {
			if c.Name != "" {
				t.Errorf("seat 1 sees %q in teammate seat %d's hand", c.Name, seat)
			}
		}
	}
}
