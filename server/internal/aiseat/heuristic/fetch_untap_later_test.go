package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fetch_untap_later_test.go — #8492: Evolving Wilds before Fabled
// Passage when both would fetch a tapped land now.

const wildsLabel = "{T}, Sacrifice this land: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle."

func evolvingWilds(id string) protocol.CardView {
	c := land(id, 0)
	c.Name, c.TypeLine, c.ManaAbilities = "Evolving Wilds", "Land", nil
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: wildsLabel,
		Purpose: &protocol.PurposeView{Lands: 1, Answers: &[]string{"value"}}}}
	c.Purpose = &protocol.PurposeView{LandEntry: "untapped"}
	return c
}

// fetchHand is bot180's seed 1800000, round 1, seat 1: Fabled Passage,
// Evolving Wilds, a Mountain and a Forest in hand beside two-mana
// spells, `others` untapped lands already down, and the Passage offered
// first, as it was when the tie went to it.
func fetchHand(t *testing.T, others int) aiseat.Input {
	t.Helper()
	passage, wilds := fabledPassage(cardID(1)), evolvingWilds(cardID(2))
	passage.Purpose = &protocol.PurposeView{LandEntry: "untapped"}
	mountain, forest := land(cardID(3), 0), land(cardID(4), 0)
	mountain.Name, mountain.TypeLine = "Mountain", "Basic Land — Mountain"
	forest.Name, forest.TypeLine = "Forest", "Basic Land — Forest"
	signet := spell(cardID(20), 0, "Arcane Signet", "{2}")
	signet.TypeLine = "Artifact"
	mine := spell(cardID(21), 0, "Howling Mine", "{2}")
	mine.TypeLine = "Artifact"
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(passage, wilds, mountain, forest, signet, mine)),
			newSeat(1, withHandCount(7)), newSeat(2, withHandCount(7)), newSeat(3, withHandCount(7)),
		},
		withBattlefield(manaLands(others, 0, 100)...),
		withTurn(1+4*others, 0, "precombat_main"),
	)
	moves := []legal.Move{passMove(0)}
	for _, c := range []protocol.CardView{passage, wilds, mountain, forest} {
		m := landMove(t, 0, c.InstanceID)
		m.Label = "Play " + c.Name
		moves = append(moves, m)
	}
	return input(0, v, moves...)
}

func TestWildsBeforePassageOnTurnOne8492(t *testing.T) {
	in := fetchHand(t, 0)
	off := withConfig(func(c *heuristic.Config) { c.FetchUntapLaterWaits = false })
	if got := chose(t, in, decide(t, off, in)); !strings.Contains(got, "Fabled Passage") {
		t.Fatalf("back-out chose %q; want it to reproduce the Passage first", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); !strings.Contains(got, "Evolving Wilds") {
		t.Errorf("chose %q (%s); want Evolving Wilds, whose land never untaps, before the Passage", got, d.Reason)
	}
}

// With three other lands the Passage's land is the fourth and untaps, so
// the Passage is not held back for the Wilds.
func TestPassageNotHeldBackBesideThreeLands8492(t *testing.T) {
	in := fetchHand(t, 3)
	off := withConfig(func(c *heuristic.Config) { c.FetchUntapLaterWaits = false })
	was := chose(t, in, decide(t, off, in))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != was || strings.Contains(got, "Evolving Wilds") {
		t.Errorf("beside three lands chose %q, %q with the switch off; want the same, not the Wilds", got, was)
	}
}
