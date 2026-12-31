package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// riteWindowPick decides seed 20110800's seq-3134 window (data201) with
// the library history group-hug's seat had then: 31, 27 and 19 cards at
// the start of its last three turns, 15 now.
func riteWindowPick(t *testing.T, in aiseat.Input) string {
	t.Helper()
	p := New()
	p.libGame = in.View.ID + "/" + in.Seat.String()
	p.libMarks = []libraryMark{{turn: 11, count: 31}, {turn: 12, count: 27}, {turn: 13, count: 19}}
	d, err := p.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if d.Index < 0 {
		return "<decline>"
	}
	t.Logf("%s: %s", in.Moves[d.Index].Label, d.Reason)
	return in.Moves[d.Index].Label
}

// Heads-up, 15 cards against 44, the library losing eight a turn: Rites
// of Flourishing's own extra cards come from under the clock's floor, so
// it is not cast with leftover mana (develop casts it, as in the game).
func TestRitesOfFlourishingHeldWhenTheLibraryClockRunsOut(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data201-rites-heads-up.json.gz")
	if got := riteWindowPick(t, in); strings.HasPrefix(got, "Cast Rites") || strings.HasPrefix(got, "Cast Howling Mine") {
		t.Errorf("chose %q with 15 cards left against the clock", got)
	}
}

// The cost is only the cards from under the floor: a full library pays
// nothing, a short one pays a hand card for each step under it.
func TestSharedDrawClockCostReadsTheFloor(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data201-rites-heads-up.json.gz")
	p := New()
	st := p.newState(in)
	if got := p.sharedDrawClockCost(st, 1); got != 0 {
		t.Errorf("15 cards at a clock of 1 (no history): cost %.2f, want 0", got)
	}
	p.libGame = in.View.ID + "/" + in.Seat.String()
	p.libMarks = []libraryMark{{turn: 11, count: 31}, {turn: 12, count: 27}, {turn: 13, count: 19}}
	if got, want := p.sharedDrawClockCost(st, 1), -float64(engineTurns)*st.w.Hand; got != want {
		t.Errorf("15 cards at a clock of 8: cost %.2f, want %.2f", got, want)
	}
	st.seat.Library.Count = 90
	if got := p.sharedDrawClockCost(st, 1); got != 0 {
		t.Errorf("90 cards at a clock of 8: cost %.2f, want 0", got)
	}
	cfg := DefaultConfig()
	cfg.PriceLibraryClock = false
	if got := NewWithConfig(cfg).sharedDrawClockCost(st, 1); got != 0 {
		t.Errorf("with the switch off: cost %.2f, want 0", got)
	}
}
