package heuristic_test

import (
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
