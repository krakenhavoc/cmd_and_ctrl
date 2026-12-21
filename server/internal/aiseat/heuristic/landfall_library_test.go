package heuristic_test

import (
	"context"

	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_library_test.go is #6696's Config.LandfallKeepsLibrary: a
// land drop whose landfall draws and mills empty the library is not made.

// landfallDeckBoard is judged-9685ef5d-1999-s2's shape: Tatyova draws
// and Icetill Explorer mills one card per land, with `library` cards
// left and a Forest in hand.
func landfallDeckBoard(library int) protocol.GameView {
	tatyova := creature(cardID(1), 0, "Tatyova, Benthic Druid", 3, 3)
	tatyova.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Tatyova — gain 1 life and draw a card (landfall)",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Draws: 1, LifeGain: 1}}}}
	icetill := creature(cardID(2), 0, "Icetill Explorer", 2, 4)
	icetill.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Mill a card",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Mills: 1}}}}
	forest := land(cardID(50), 0)
	forest.Name, forest.TypeLine = "Forest", "Basic Land — Forest"
	return newView([]protocol.PlayerView{newSeat(0, withLibraryCount(library), withHand(forest)), newSeat(1)},
		withBattlefield(tatyova, icetill), withTurn(9, 0, "precombat_main"))
}

func TestALandDropThatDecksTheBotIsNotMade(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.LandfallKeepsLibrary = false
	for _, tc := range []struct {
		name    string
		library int
		pol     *heuristic.Policy
		want    string
	}{
		{"two cards: draw and mill empty it", 2, heuristic.New(), "Pass priority"},
		{"one card", 1, heuristic.New(), "Pass priority"},
		{"three cards: one is left", 3, heuristic.New(), "Play Mountain"},
		{"two cards, switch off", 2, heuristic.NewWithConfig(off), "Play Mountain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			moves := []legal.Move{passMove(0), landMove(t, 0, cardID(50))}
			d := decide(t, tc.pol, input(0, landfallDeckBoard(tc.library), moves...))
			if got := moves[d.Index].Label; got != tc.want {
				t.Fatalf("chose %q (%s), want %q", got, d.Reason, tc.want)
			}
		})
	}
}

// searchDeckBoard is judged-9685ef5d-1999-s2's other two picks: with
// Tatyova and Icetill Explorer out and `library` cards left, Kodama's
// Reach in hand (one land onto the battlefield, one to hand) and a
// fetch land on the battlefield, with mana for the Reach.
func searchDeckBoard(library int) (protocol.GameView, protocol.CardView, protocol.CardView) {
	v := landfallDeckBoard(library)
	reach := sorcery(cardID(60), 0, "Kodama's Reach", "{2}{G}", &protocol.PurposeView{Lands: 1, Tutors: 1})
	fetch := fetchLand(cardID(61), 1)
	for i := range v.Seats {
		if v.Seats[i].ID == seatID(0).String() {
			v.Seats[i].Hand.Cards = []protocol.CardView{reach}
			v.Seats[i].Hand.Count = 1
		}
	}
	v.Battlefield.Cards = append(v.Battlefield.Cards, fetch)
	for i := range 3 {
		f := land(cardID(70+i), 0)
		f.Name, f.TypeLine = "Forest", "Basic Land — Forest"
		v.Battlefield.Cards = append(v.Battlefield.Cards, f)
	}
	return v, reach, fetch
}

// TestALandSearchThatDecksTheBotIsNotMade is #6696's
// Config.SearchKeepsLibrary: Kodama's Reach takes two cards from the
// library and its land sets off Tatyova's draw and Icetill's mill, and
// Evolving Wilds takes one plus the same two. With the library at or
// under that, neither is made; with room, each is.
func TestALandSearchThatDecksTheBotIsNotMade(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.SearchKeepsLibrary = false
	for _, tc := range []struct {
		name    string
		library int
		pol     *heuristic.Policy
		reach   bool // Kodama's Reach is above passing
		fetch   bool // the fetch is above passing
	}{
		{"three cards: the fetch takes them all", 3, heuristic.New(), false, false},
		{"four cards: the Reach takes them all", 4, heuristic.New(), false, true},
		{"five cards: one is left", 5, heuristic.New(), true, true},
		{"three cards, switch off", 3, heuristic.NewWithConfig(off), true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, reach, fetch := searchDeckBoard(tc.library)
			moves := []legal.Move{passMove(0), castMove(t, 0, reach.InstanceID, "Cast Kodama's Reach"), fetchMove(t, fetch.InstanceID)}
			vals := map[int]float64{}
			for _, c := range tc.pol.Rank(context.Background(), input(0, v, moves...)) {
				vals[c.Index] = c.Value
			}
			if got := vals[1] > vals[0]; got != tc.reach {
				t.Errorf("Kodama's Reach %.2f against passing %.2f: above passing %v, want %v", vals[1], vals[0], got, tc.reach)
			}
			if got := vals[2] > vals[0]; got != tc.fetch {
				t.Errorf("fetch %.2f against passing %.2f: above passing %v, want %v", vals[2], vals[0], got, tc.fetch)
			}
		})
	}
}
