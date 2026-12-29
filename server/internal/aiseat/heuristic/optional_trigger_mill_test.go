package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// optional_trigger_mill_test.go covers #10147: #7175's library floor
// (Config.MillsKeepLibrary) reads an optional trigger's "you may mill",
// not only a confirm's.

// titaniaMillBoard is seat 0's main phase asked Titania, Nature's Force's
// "mill three cards?" with `library` cards left.
func titaniaMillBoard(t *testing.T, library int) ([]legal.Move, protocol.GameView) {
	const id = "titania-mill"
	v := newView([]protocol.PlayerView{newSeat(0, withLife(55), withLibraryCount(library)), newSeat(1)},
		withTurn(13, 0, "precombat_main"), withBattlefield(lands(4)...),
		withChoice(protocol.PendingChoiceView{
			ID: id, Kind: "trigger_prompt", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Reason: "Titania, Nature's Force — mill three cards?", AcceptLabel: "Yes", DeclineLabel: "No",
			AcceptMills: 3,
		}))
	yes := choiceMove(t, 0, id, "Yes", map[string]any{"apply": true})
	no := choiceMove(t, 0, id, "No", map[string]any{"apply": false})
	return []legal.Move{yes, no}, v
}

// 16801006 T13: yes at 18, 15 and 8 cards, then an empty draw at 55 life.
// That board's draw engines raised the floor past 20; this bare one keeps
// the dredge floor of 10.
func TestOptionalTriggerMillKeepsTheLibrary(t *testing.T) {
	for _, tc := range []struct {
		library int
		want    string
	}{
		{8, "No"},
		{12, "No"},
		{40, "Yes"},
	} {
		moves, v := titaniaMillBoard(t, tc.library)
		in := input(0, v, moves...)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("at %d cards chose %q, want %q", tc.library, got, tc.want)
		}
	}
	moves, v := titaniaMillBoard(t, 8)
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, millsFree(), in)); got != "Yes" {
		t.Errorf("with MillsKeepLibrary off chose %q; the test no longer shows the difference", got)
	}
}
