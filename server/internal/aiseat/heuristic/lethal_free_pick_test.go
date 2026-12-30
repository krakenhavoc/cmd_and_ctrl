package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestKillLineCastsItsRemovalAtTheBestPick is #10082's window (seed
// 3211100, curated table 1, turn 12): esper-control's line is "Mortify,
// then Ambition's Cost kills heuristic0", the casts paying Y'shtola's
// drain. Mortify's target doesn't change the kill, so it goes at Avenger
// of Zendikar, not the first Plant token the move list offered. With the
// switch off it goes at the Plant as before.
func TestKillLineCastsItsRemovalAtTheBestPick(t *testing.T) {
	in := loadWindow(t, "10082-mortify-at-a-plant")
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	// #9291: every pair of the window's casts kills with 1 to spare, so
	// the tie goes to the pair the scorer prices higher: Murder and Mortify,
	// not the last pair tried (Mortify, then Ambition's Cost). Either
	// removal spell is cast first, at the Avenger.
	if got := in.Moves[d.Index].Label; got != "Cast Mortify targeting Avenger of Zendikar" && got != "Cast Murder targeting Avenger of Zendikar" {
		t.Errorf("chose %q (%s), want Mortify or Murder at Avenger of Zendikar", got, d.Reason)
	}
	if !strings.HasPrefix(d.Reason, "lethal line: ") || !strings.Contains(d.Reason, "kills heuristic0") {
		t.Errorf("reason %q, want a kill line on heuristic0", d.Reason)
	}
	off := DefaultConfig()
	off.KillPicksBestTarget = false
	if got, want := decideLabel(t, off, in), "Cast Mortify targeting Plant"; got != want {
		t.Errorf("switch off: chose %q, want %q as before", got, want)
	}
}
