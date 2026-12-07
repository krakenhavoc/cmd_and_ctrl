package protocol

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// rank_view_test.go — S82 seam S7-21: PlayerView.rank is public; its
// command-zone activations are the owner's, as a vanguard's are.
func TestRankViewIsPublicAndItsAbilitiesAreTheOwners(t *testing.T) {
	g := game.NewGame()
	for i := range 2 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.StartWithSource(nil); err != nil {
		t.Fatal(err)
	}
	owner, other := g.Seats[0], g.Seats[1]
	g.GiveRankForTest(owner.ID, game.Card{
		Name: "View Officer (Rank)", TypeLine: "Rank",
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:  "{0}: Do nothing.",
			Zones:  []game.ZoneKind{game.ZoneCommand},
			Effect: func(*game.Game, *game.StackItem) error { return nil },
		}},
	})
	v := ViewOfGame(g)
	for _, viewer := range []struct {
		id    string
		owner bool
	}{{owner.ID.String(), true}, {other.ID.String(), false}} {
		fv := FilterViewFor(v, viewer.id)
		seat := fv.Seats[0]
		if seat.Rank == nil || seat.Rank.Name != "View Officer (Rank)" {
			t.Fatalf("viewer %s: rank %+v, want the public card", viewer.id, seat.Rank)
		}
		if seat.Vanguard != nil {
			t.Errorf("the rank is shown as a vanguard")
		}
		if got := len(seat.Rank.ZoneAbilities) > 0; got != viewer.owner {
			t.Errorf("viewer owner=%v sees zone abilities %v", viewer.owner, got)
		}
		if fv.Seats[1].Rank != nil {
			t.Errorf("a seat with no rank shows one")
		}
		for _, e := range seat.Emblems {
			if e.Label == "View Officer (Rank)" {
				t.Errorf("the rank is listed as an emblem")
			}
		}
	}
}
