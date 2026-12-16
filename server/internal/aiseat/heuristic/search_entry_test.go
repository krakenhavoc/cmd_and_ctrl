package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_entry_test.go pins Config.SearchUntappedLands (#6634,
// judged-7d148c25-702-s1): a fetch takes the dual that enters untapped
// and lets Infernal Grasp be held up, not the tri-land that enters
// tapped.

func entering(entry string) func(*protocol.CardView) {
	return func(c *protocol.CardView) { c.Purpose = &protocol.PurposeView{LandEntry: entry} }
}

func TestAFetchTakesTheUntappedLandThatUnlocksAnInstant(t *testing.T) {
	grasp := spell(cardID(1), 0, "Infernal Grasp", "{1}{B}")
	krasis := creature(cardID(2), 0, "Hydroid Krasis", 0, 0, func(c *protocol.CardView) { c.ManaCost = "{G}{U}" })
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(21), 0, "Mountain", "Basic Land — Mountain", "{R}"),
	}
	bf[0].Tapped = true
	tower := manaLand(cardID(10), 0, "Raffine's Tower", "Land — Plains Island Swamp", "{W|U|B}")
	entering("tapped")(&tower)
	sea := manaLand(cardID(11), 0, "Underground Sea", "Land — Island Swamp", "{U|B}")
	entering("untapped")(&sea)
	in := searchFor(t, newSeat(0, withHand(grasp, krasis)), bf, tower, sea)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Underground Sea" {
		t.Errorf("chose %q, want the untapped dual that casts the Grasp", got)
	}
	off := heuristic.DefaultConfig()
	off.SearchUntappedLands = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "take Raffine's Tower" {
		t.Errorf("SearchUntappedLands off chose %q, want the three-colour land", got)
	}
}
