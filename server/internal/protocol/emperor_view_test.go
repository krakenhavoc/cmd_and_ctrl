package protocol

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// emperor_view_test.go: the wire half of the Emperor variant (ADR 0250).

func emperorForView(t *testing.T) (*game.Game, []string) {
	t.Helper()
	g := game.NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Emperor: &on}); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i := range game.EmperorSeats {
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
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g, ids
}

// CR 809.7: in the Emperor variant teammates may review each other's
// hands, though their resources are not shared; the other team may not.
func TestEmperorTeammateSeesTheHand(t *testing.T) {
	g, ids := emperorForView(t)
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
	// Seats 0–2 are team 1 and 3–5 team 2 (CR 809.1).
	if n := known(ids[1], 0); n == 0 {
		t.Error("the emperor sees none of its general's hand")
	}
	if n := known(ids[2], 0); n == 0 {
		t.Error("a general sees none of the other general's hand")
	}
	if n := known(ids[3], 0); n != 0 {
		t.Errorf("an opponent sees %d cards of a hand", n)
	}
	v := ViewOfGameFor(g, ids[0])
	for i, s := range v.Seats {
		if s.Team != i/game.EmperorTeamSize+1 {
			t.Errorf("seat %d: team %d", i, s.Team)
		}
	}
}
