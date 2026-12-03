package deck

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// contraptions_test.go — a deck's Contraption cards (game/contraptions.go,
// #6479 S7-08) are its Contraption deck: routed by type line wherever the
// list named them, not one of the 100, seated face down in the command
// zone.

func contraptionCards(n int) []cards.Card {
	out := make([]cards.Card, 0, n)
	for i := range n {
		out = append(out, basicLegal(fmt.Sprintf("Contraption %02d", i), "Artifact — Contraption"))
	}
	return out
}

func TestPrintsContraption(t *testing.T) {
	for typeLine, want := range map[string]bool{
		"Artifact — Contraption":    true,
		"Artifact — Attraction":     false,
		"Artifact Creature — Robot": false,
		"Sorcery":                   false,
	} {
		if got := PrintsContraption(basicLegal("X", typeLine)); got != want {
			t.Errorf("%q: %v, want %v", typeLine, got, want)
		}
	}
}

func TestContraptionsReachTheContraptionDeck(t *testing.T) {
	cmd := basicLegal("Test Commander", "Legendary Creature — Test", "R")
	cs := contraptionCards(3)
	idx := indexWith(append([]cards.Card{cmd, basicLegal("Lightning Bolt", "Instant", "R")}, cs...)...)
	var rows strings.Builder
	for _, c := range cs {
		fmt.Fprintf(&rows, "1 %s\n", c.Name)
	}
	for _, src := range []string{
		"Commander:\n1 Test Commander\n\nDeck:\n1 Lightning Bolt\n\nContraptions:\n" + rows.String(),
		"Commander:\n1 Test Commander\n\nDeck:\n1 Lightning Bolt\n" + rows.String(),
	} {
		entries, err := ParseText(src)
		if err != nil {
			t.Fatal(err)
		}
		list, err := Resolve(idx, "t", entries)
		if err != nil {
			t.Fatal(err)
		}
		if len(list.Contraptions) != 3 || len(list.Mainboard) != 1 || len(list.Attractions) != 0 {
			t.Errorf("%d Contraptions, %d main deck cards, want 3 and 1", len(list.Contraptions), len(list.Mainboard))
		}
	}
}

func TestAContraptionDeckSeatsInTheCommandZone(t *testing.T) {
	list := legalDeck()
	list.Contraptions = contraptionCards(3)
	if !strings.Contains(list.Text(), "Contraptions:\n") {
		t.Error("no Contraptions section in the saved text")
	}
	out := list.ToGameCards()
	if len(out) != 103 {
		t.Fatalf("%d game cards, want 100 + 3", len(out))
	}
	for _, c := range out[100:] {
		if !c.ContraptionBack || c.AstrotoriumBack {
			t.Errorf("%s: contraption back %v astrotorium %v", c.Name, c.ContraptionBack, c.AstrotoriumBack)
		}
	}
	p := seatAndCount(t, list)
	if len(p.ContraptionDeckCards()) != 3 || p.Library.Size()+p.Command.Size() != 100 {
		t.Errorf("seated %d Contraptions, library+command %d", len(p.ContraptionDeckCards()), p.Library.Size()+p.Command.Size())
	}
}
