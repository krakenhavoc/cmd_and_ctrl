package heuristic

import (
	"strings"
	"testing"
)

// doomed_tap_test.go covers #7303: Config.DoomedTapRows (doomed_tap.go).

const dowserDig = "Leyline Dowser: {1}, {T}: Mill a card."

// TestADoomedTapRowIsUsedBeforeTheWipe pins judged-d01c09d9-1514-s3: the
// bot's own Nevinyrral's Disk is on the stack and will destroy Leyline
// Dowser, so the Dowser's dig is used first.
func TestADoomedTapRowIsUsedBeforeTheWipe(t *testing.T) {
	in := loadStrengthPosition(t, "judged-d01c09d9-1514-s3")
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, dowserDig) {
		t.Errorf("on: chose %q, want the Dowser's dig", got)
	}
	off := DefaultConfig()
	off.DoomedTapRows = false
	if got := decidedLabel(t, off, in); got != "Pass priority" {
		t.Errorf("off: chose %q, want the old pass", got)
	}
}

// TestATapRowWaitsWithoutTheWipe is the guard: with the Disk's
// activation gone from the stack (Valgavoth's trigger is still there),
// the Dowser is not dying, and its declared value row waits for the
// stack as before.
func TestATapRowWaitsWithoutTheWipe(t *testing.T) {
	in := loadStrengthPosition(t, "judged-d01c09d9-1514-s3")
	items := in.View.StackItems[:0]
	for _, it := range in.View.StackItems {
		if it.Kind != "activated" {
			items = append(items, it)
		}
	}
	if len(items) == len(in.View.StackItems) {
		t.Fatal("no activation on the stack")
	}
	in.View.StackItems = items
	if got := decidedLabel(t, DefaultConfig(), in); strings.HasPrefix(got, dowserDig) {
		t.Errorf("chose %q, want the row to wait", got)
	}
}

func TestDoomedTapRowsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !DefaultConfig().DoomedTapRows {
		t.Error("DefaultConfig: DoomedTapRows is off")
	}
	if BaselineConfig().DoomedTapRows {
		t.Error("BaselineConfig: DoomedTapRows is on")
	}
}
