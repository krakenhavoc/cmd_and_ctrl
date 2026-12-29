package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestRemovalGoesAtThePickTheChipHoldKept is #10086's window (seed
// 3211209, curated table 3, turn 6): Chief of the Foundry leads five
// artifact creatures at orzhov-aristocrats on 37 life. The chip hold sets
// the Infernal Grasp cast at Chief aside, the weaker cast at Sai clears
// the bar, and atBestPick moves it to Walking Ballista at home. The card
// is spent either way, so it goes at Chief. With the switch off it goes at
// the Ballista as before.
func TestRemovalGoesAtThePickTheChipHoldKept(t *testing.T) {
	in := loadWindow(t, "10086-grasp-under-chief")
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := in.Moves[d.Index].Label, "Cast Infernal Grasp targeting Chief of the Foundry"; got != want {
		t.Errorf("chose %q (%s), want %q", got, d.Reason, want)
	}
	if !strings.Contains(d.Reason, "at the pick the chip hold kept") {
		t.Errorf("reason %q, want the chip hold's pick named", d.Reason)
	}
	off := DefaultConfig()
	off.BestPickTakesChipHold = false
	if got, want := decideLabel(t, off, in), "Cast Infernal Grasp targeting Walking Ballista"; got != want {
		t.Errorf("switch off: chose %q, want %q as before", got, want)
	}
}
