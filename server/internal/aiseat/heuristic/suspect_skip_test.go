package heuristic

import "testing"

// suspect_skip_test.go is #7534's Config.WardCostReadsRow and
// Config.SuspectSkipsSuspected on judged48's judged-5b706434-1062-s0
// (seed 7585302, round 7): Nelly Borca's "suspect target creature, then
// goad all suspected creatures" with every land tapped, over Octavia,
// Living Thesis (ward {8}), an Ape that is already suspected, Angrath's
// Marauders and Stella Lee.
func TestNellySuspectsNeitherOctaviaNorTheSuspectedApe(t *testing.T) {
	const id = "judged-5b706434-1062-s0"
	const pick = "target creature targeting "
	got := pickedLabel(t, DefaultConfig(), id)
	if got == pick+"Octavia, Living Thesis" || got == pick+"Ape" {
		t.Fatalf("with both switches Nelly suspected %q", got)
	}
	noWard := DefaultConfig()
	noWard.WardCostReadsRow = false
	if got := pickedLabel(t, noWard, id); got != pick+"Octavia, Living Thesis" {
		t.Errorf("without WardCostReadsRow Nelly suspected %q, want Octavia (the window as played)", got)
	}
	noSkip := DefaultConfig()
	noSkip.SuspectSkipsSuspected = false
	if got := pickedLabel(t, noSkip, id); got != pick+"Ape" {
		t.Errorf("without SuspectSkipsSuspected Nelly suspected %q, want the Ape", got)
	}
}
