package heuristic

import "testing"

// #10111 (judged137, seed 13710400, turn 4): the bot held Swift End at
// Atraxa, Praetors' Voice for an opponent's turn (+4.20), then cast
// Murderous Rider as a creature in the same main phase (+3.25), so the
// held removal card, adventure and all, was gone. The window is the
// strength position, as the decision log recorded it.
func TestHeldSwiftEndIsNotCastAsMurderousRider(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-175788f4-133-s0.json.gz")
	if got := decideLabel(t, DefaultConfig(), in); got == "Cast Murderous Rider" {
		t.Errorf("switch on: chose %q, want the held card kept for Swift End", got)
	}
	off := DefaultConfig()
	off.HeldRemovalKeepsOtherCasts = false
	if got := decideLabel(t, off, in); got != "Cast Murderous Rider" {
		t.Errorf("switch off: chose %q, want the logged creature cast", got)
	}
}

// A cast of the held card worth more than the held cast still goes, and
// a cast of another card is not the switch's to stop.
func TestTakeCastsHeldRemovalCard(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-175788f4-133-s0.json.gz")
	p := NewWithConfig(DefaultConfig())
	idx := map[string]int{}
	for i, m := range in.Moves {
		idx[m.Label] = i
	}
	rider, swift, grasp, sergeant := idx["Cast Murderous Rider"], idx["Cast Swift End targeting Atraxa, Praetors' Voice"],
		idx["Cast Infernal Grasp targeting Atraxa, Praetors' Voice"], idx["Cast Dusk Legion Sergeant"]
	held, vals := []int{swift, grasp}, []float64{4.20, 3.60}
	if !p.takeCastsHeldRemovalCard(in.Moves, rider, 3.25, held, vals) {
		t.Error("the Rider at 3.25 under a held Swift End at 4.20: want it to wait")
	}
	if p.takeCastsHeldRemovalCard(in.Moves, rider, 5.00, held, vals) {
		t.Error("the Rider at 5.00 is worth more than the held Swift End: want it taken")
	}
	if p.takeCastsHeldRemovalCard(in.Moves, sergeant, 1.00, held, vals) {
		t.Error("Dusk Legion Sergeant is another card: want it left to the other filters")
	}
	if p.takeCastsHeldRemovalCard(in.Moves, swift, 4.20, held, vals) {
		t.Error("the held cast itself is not stopped")
	}
	// The same face at another target is the hold's own release, not
	// this switch's: Swift End at the Shapeshifter under the held Swift
	// End at Atraxa goes on to the other filters.
	if other := idx["Cast Swift End targeting Shapeshifter"]; p.takeCastsHeldRemovalCard(in.Moves, other, 1.00, held, vals) {
		t.Error("Swift End at another target: want it left to the hold's release and KeepBestPick")
	}
	off := NewWithConfig(func() Config { c := DefaultConfig(); c.HeldRemovalKeepsOtherCasts = false; return c }())
	if off.takeCastsHeldRemovalCard(in.Moves, rider, 3.25, held, vals) {
		t.Error("switch off: want nothing stopped")
	}
}
