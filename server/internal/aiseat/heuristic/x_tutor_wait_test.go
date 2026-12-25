package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// x_tutor_wait_test.go — #8076: an X library search waits for a much
// bigger X.

// zenith is a Finale of Devastation shape: an X sorcery that searches
// for a card of mana value X or less.
func zenith() protocol.CardView {
	return sorcery(cardID(70), 0, "Finale of Devastation", "{X}{G}{G}", &protocol.PurposeView{SearchesForX: true})
}

// zenithCast is the window: forests Forests, the first untapped of them
// untapped, a Finale in hand cast for X, and a pass.
func zenithCast(t *testing.T, forestsN, untapped, x int, hand ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	f := zenith()
	board := forests(forestsN, 40)
	for i := untapped; i < len(board); i++ {
		board[i].Tapped = true
	}
	v := earlyBoard(11, append([]protocol.CardView{f}, hand...), board)
	m := castMove(t, 0, f.InstanceID, "Cast Finale of Devastation")
	m.Params = mustJSON(t, map[string]any{"instance_id": f.InstanceID, "from_zone": "hand", "x_value": x})
	return v, []legal.Move{passMove(0), m}
}

// Seed 8501000, turn 11, seat 0 (bot85): Finale of Devastation for X=1 on
// 22 permanents, three of them untapped, found Stitcher's Supplier. Next
// turn's X is 18.
func TestFinaleWaitsForNextTurnsX(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.XSearchWaits = false })
	v, moves := zenithCast(t, 20, 3, 1)
	if got := chosen(t, off, v, moves...); got != "Cast Finale of Devastation" {
		t.Fatalf("with the switch off the bot chose %q, want the cast", got)
	}
	if got := chosen(t, heuristic.New(), v, moves...); got != "Pass priority" {
		t.Errorf("the bot chose %q, want to hold Finale for next turn's X", got)
	}
}

// An early Zenith for a mana creature still goes: two lands, X=1.
func TestAnEarlyZenithIsStillCast(t *testing.T) {
	for _, tc := range []struct {
		name            string
		lands, untapped int
		x               int
	}{
		{"X=1 on three lands", 3, 3, 1},
		{"X=3 on five lands", 5, 5, 3},
		{"the whole X late", 18, 18, 16},
	} {
		v, moves := zenithCast(t, tc.lands, tc.untapped, tc.x)
		if got := chosen(t, heuristic.New(), v, moves...); got != "Cast Finale of Devastation" {
			t.Errorf("%s: the bot chose %q, want the cast", tc.name, got)
		}
	}
}

// Green Sun's Zenith (SearchesLibrary as well) is held the same way.
func TestZenithDeclaredSearchWaits(t *testing.T) {
	g := sorcery(cardID(71), 0, "Green Sun's Zenith", "{X}{G}", &protocol.PurposeView{SearchesLibrary: true, SearchesForX: true})
	board := forests(20, 40)
	for i := 4; i < len(board); i++ {
		board[i].Tapped = true
	}
	v := earlyBoard(11, []protocol.CardView{g}, board)
	m := castMove(t, 0, g.InstanceID, "Cast Green Sun's Zenith")
	m.Params = mustJSON(t, map[string]any{"instance_id": g.InstanceID, "from_zone": "hand", "x_value": 3})
	if got := chosen(t, heuristic.New(), v, passMove(0), m); got != "Pass priority" {
		t.Errorf("the bot chose %q, want to hold Green Sun's Zenith for next turn's X", got)
	}
}
