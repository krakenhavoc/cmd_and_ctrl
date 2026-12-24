package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// decking_mill_test.go pins Config.PriceDeckingMills and
// Config.DeckingMillBeforeMain (#7655): a mill that takes an opponent's last
// card is a kill, and any other mill is not.

const folioRow = "{2}{U}, {T}: Each opponent mills cards equal to the number of cards in their hand"

func TestADeckingMillGoesInTheUpkeep(t *testing.T) {
	theirs := protocol.PurposeView{EachOpponentMillsCounted: "cards_in_their_hand"}
	for _, tc := range []struct {
		name          string
		pv            protocol.PurposeView
		mine          int
		hand, library int
		taken         bool
	}{
		{"their hand takes the last card", theirs, 1, 21, 18, true},
		{"exactly the library", theirs, 1, 18, 18, true},
		{"one card short", theirs, 1, 17, 18, false},
		{"already empty", theirs, 1, 5, 0, false},
		{"a printed number", protocol.PurposeView{EachOpponentMills: 10}, 1, 2, 10, true},
		{"the bot's own hand", protocol.PurposeView{EachOpponentMillsCounted: "cards_in_your_hand"}, 6, 1, 6, true},
		{"the bot's own hand falls short", protocol.PurposeView{EachOpponentMillsCounted: "cards_in_your_hand"}, 5, 9, 6, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			folio := emptyWhenRow(land(cardID(1), 0), folioRow, "{2}{U}", tc.pv)
			folio.Name, folio.TypeLine = "Folio of Fancies", "Artifact"
			folio.ActivatedAbilities[0].TapCost = true
			v := newView([]protocol.PlayerView{newSeat(0, withHandCount(tc.mine)), newSeat(1, withHandCount(tc.hand), withLibraryCount(tc.library)), newSeat(2)},
				withBattlefield(folio, land(cardID(10), 0), land(cardID(11), 0), land(cardID(12), 0)), withTurn(9, 0, "upkeep"))
			move := activate(t, 0, cardID(1), "Folio of Fancies: "+folioRow, nil)
			in := input(0, v, passMove(0), move)
			want := passMove(0).Label
			if tc.taken {
				want = move.Label
			}
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != want {
				t.Errorf("chose %q (%s), want %q", got, d.Reason, want)
			}
			if tc.taken && !strings.Contains(d.Reason, "mills Seat1's whole library") {
				t.Errorf("reason %q does not name the library", d.Reason)
			}
			for name, off := range map[string]func(*heuristic.Config){
				"PriceDeckingMills":     func(c *heuristic.Config) { c.PriceDeckingMills = false },
				"DeckingMillBeforeMain": func(c *heuristic.Config) { c.DeckingMillBeforeMain = false },
			} {
				if got := chose(t, in, decide(t, withConfig(off), in)); got != passMove(0).Label {
					t.Errorf("%s off chose %q, want a pass before the main phase", name, got)
				}
			}
		})
	}
}

// TestADeckingMillSpellBeatsAnotherCast: Fractured Sanity's 14 at a library
// of 14 goes before a creature, and at one of 15 it does not.
func TestADeckingMillSpellBeatsAnotherCast(t *testing.T) {
	sanity := spell(cardID(1), 0, "Fractured Sanity", "{U}{U}{U}")
	sanity.Purpose = &protocol.PurposeView{MillPlan: true, EachOpponentMills: 14}
	giant := creature(cardID(2), 0, "Hill Giant", 6, 6)
	giant.ManaCost = "{3}"
	for library, want := range map[int]string{14: "Cast Fractured Sanity", 15: "Cast Hill Giant"} {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(sanity, giant)), newSeat(1, withLibraryCount(library)), newSeat(2)},
			withBattlefield(lands(3)...), withTurn(9, 0, "precombat_main"))
		in := input(0, v, passMove(0), castMove(t, 0, cardID(1), "Cast Fractured Sanity"), castMove(t, 0, cardID(2), "Cast Hill Giant"))
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
			t.Errorf("library %d: chose %q, want %q", library, got, want)
		}
		off := withConfig(func(c *heuristic.Config) { c.PriceDeckingMills = false })
		if got := chose(t, in, decide(t, off, in)); got != "Cast Hill Giant" {
			t.Errorf("library %d: PriceDeckingMills off chose %q, want Hill Giant", library, got)
		}
	}
}
