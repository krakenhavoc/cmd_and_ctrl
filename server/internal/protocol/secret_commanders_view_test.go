package protocol

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// secret_commanders_view_test.go — S82 GAP10 seam S10-03: at a table with
// Command From the Shadows, a commander in the command zone is its owner's
// to see and a card back to everyone else, until it is cast.

const secretCommandersTestOracle = "00000000-0000-0000-0000-00000000c005"

func TestSecretCommanderIsABackToEveryoneButItsOwner(t *testing.T) {
	prev := game.CatalogSecretCommanders
	game.CatalogSecretCommanders = func(key string) bool { return key == secretCommandersTestOracle }
	t.Cleanup(func() { game.CatalogSecretCommanders = prev })
	g := game.NewGame()
	for i := 0; i < 2; i++ {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Secret Commander %d", i), uuid.Nil)}
		for j := 0; j < 20; j++ {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if i == 1 {
			c := game.NewCard("Command From the Shadows", uuid.Nil)
			c.TypeLine = "Conspiracy"
			c.OracleID = secretCommandersTestOracle
			c.IsSideboard = true
			deck = append(deck, c)
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.StartWithSource(nil); err != nil {
		t.Fatal(err)
	}
	owner, opp := g.Seats[0].ID.String(), g.Seats[1].ID.String()
	for _, tc := range []struct {
		viewer string
		want   bool
	}{
		{owner, true},
		{opp, false},
		{SpectatorViewerID, false},
	} {
		v := ViewOfGameFor(g, tc.viewer)
		cards := v.Seats[0].Command.Cards
		if len(cards) != 1 {
			t.Fatalf("viewer %s: %d command-zone cards on seat 0", tc.viewer, len(cards))
		}
		c := cards[0]
		if named := c.Name == "Secret Commander 0" && c.IsCommander; named != tc.want {
			t.Errorf("viewer %s: commander named %q (commander %v), want shown %v", tc.viewer, c.Name, c.IsCommander, tc.want)
		}
	}
}
