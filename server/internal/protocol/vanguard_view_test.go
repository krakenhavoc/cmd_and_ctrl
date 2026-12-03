package protocol

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// vanguard_view_test.go — ADR 0232 §6: PlayerView.vanguard is public, with
// its printed modifiers; its command-zone activations are the owner's.
func TestVanguardViewIsPublicAndItsAbilitiesAreTheOwners(t *testing.T) {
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
	g.GiveVanguardForTest(owner.ID, game.Card{
		Name: "View Avatar", TypeLine: "Vanguard", HandModifier: 1, LifeModifier: -2,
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
		if seat.Vanguard == nil || seat.Vanguard.Card.Name != "View Avatar" {
			t.Fatalf("viewer %s: vanguard %+v, want the public card", viewer.id, seat.Vanguard)
		}
		if seat.Vanguard.HandModifier != 1 || seat.Vanguard.LifeModifier != -2 {
			t.Errorf("modifiers %d/%d, want 1/-2", seat.Vanguard.HandModifier, seat.Vanguard.LifeModifier)
		}
		if got := len(seat.Vanguard.Card.ZoneAbilities) > 0; got != viewer.owner {
			t.Errorf("viewer owner=%v sees zone abilities %v", viewer.owner, got)
		}
		if fv.Seats[1].Vanguard != nil {
			t.Errorf("a seat with no vanguard shows one")
		}
		for _, e := range seat.Emblems {
			if e.Label == "View Avatar" {
				t.Errorf("the vanguard is listed as an emblem")
			}
		}
	}
}
