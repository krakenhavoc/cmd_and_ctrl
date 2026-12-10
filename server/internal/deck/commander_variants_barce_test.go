package deck

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// S82 GAP10 seam S10-03: Barce, Friend Finder's "You may play Barce and any
// other legend with one color identity or less as your commanders as though
// they each had partner."

var (
	barceFriendFinder = variantCard("Barce, Friend Finder", "Legendary Creature — Human Wizard",
		"You may play Barce and any other legend with one color identity or less as your commanders as though they each had partner.\nWhenever another legendary creature you control dies, you may put it into your command zone. It replaces one of your commanders.", "U")
	barceTwoColour  = variantCard("Two-Colour Legend", "Legendary Creature — Human", "", "W", "B")
	barceColourless = variantCard("Colourless Legend", "Legendary Artifact Creature — Golem", "")
)

func TestBarcePairsWithALegendOfOneColourOrNone(t *testing.T) {
	for name, pair := range map[string][2]cards.Card{
		"mono-white legend": {barceFriendFinder, legendCreat},
		"colourless legend": {barceFriendFinder, barceColourless},
		"listed second":     {legendCreat, barceFriendFinder},
	} {
		if vs := commanderViolations(t, pair[0], pair[1]); len(vs) != 0 {
			t.Errorf("%s: violations %+v, want none", name, vs)
		}
	}
}

func TestBarceRefusesALegendOfTwoColours(t *testing.T) {
	if vs := commanderViolations(t, barceFriendFinder, barceTwoColour); len(vs) == 0 {
		t.Error("Barce paired with a two-colour legend")
	}
	// Without Barce, two one-colour legends are no pair.
	if vs := commanderViolations(t, legendCreat, barceColourless); len(vs) == 0 {
		t.Error("two legends without partner were accepted")
	}
}
