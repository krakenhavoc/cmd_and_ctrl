package heuristic

import "testing"

// copy_set_size_test.go is #7621's Config.CopyPickReadsSetSize
// (copy_set_size.go).

const benthicPick = "Benthic Anomaly — choose one of those creatures to copy: choose "

// TestBenthicAnomalyCopiesTheFlierNotTheBiggestBody pins
// judged-f2fb51b7-1440-s0: the token is 14/15 whichever of the three
// creatures it copies, so it copies Aurelia, who flies and has haste, not
// the 8/6 Rampaging Baloths.
func TestBenthicAnomalyCopiesTheFlierNotTheBiggestBody(t *testing.T) {
	const id = "judged-f2fb51b7-1440-s0"
	if got := pickedLabel(t, DefaultConfig(), id); got != benthicPick+"Aurelia, the Law Above" {
		t.Fatalf("with CopyPickReadsSetSize the token copied %q, want Aurelia", got)
	}
	off := DefaultConfig()
	off.CopyPickReadsSetSize = false
	if got := pickedLabel(t, off, id); got != benthicPick+"Rampaging Baloths" {
		t.Fatalf("without CopyPickReadsSetSize the token copied %q, want Rampaging Baloths (the window as played)", got)
	}
}

// TestCopyWithoutASetSizeKeepsTheBiggestBody is the guard: Satya's copy is
// as big as its original, so it still copies Wurmcoil Engine.
func TestCopyWithoutASetSizeKeepsTheBiggestBody(t *testing.T) {
	const id = "judged-727b229f-1458-s3"
	off := DefaultConfig()
	off.CopyPickReadsSetSize = false
	on, was := pickedLabel(t, DefaultConfig(), id), pickedLabel(t, off, id)
	if want := "up to one other target nontoken creature you control targeting Wurmcoil Engine"; on != want || was != want {
		t.Fatalf("the copy went to %q with the switch and %q without, want %q both times", on, was, want)
	}
}
