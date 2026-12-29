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
	if got, want := in.Moves[d.Index].Label, "Cast Mortify targeting Avenger of Zendikar"; got != want {
		t.Errorf("chose %q (%s), want %q", got, d.Reason, want)
	}
	if !strings.HasPrefix(d.Reason, "lethal line: Mortify, then Ambition's Cost kills heuristic0") {
		t.Errorf("reason %q, want the same kill line", d.Reason)
	}
	off := DefaultConfig()
	off.KillPicksBestTarget = false
	if got, want := decideLabel(t, off, in), "Cast Mortify targeting Plant"; got != want {
		t.Errorf("switch off: chose %q, want %q as before", got, want)
	}
}
