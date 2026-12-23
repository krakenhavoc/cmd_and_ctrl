package heuristic

import "testing"

// counter_summary_test.go is Config.CounterPickReadsSummary
// (counter_picks.go), from #3615 judged31.

// TestHeliodsCounterGoesOnAdelineNotOnHeliod pins judged-3d3e5064-2213-s1:
// Heliod, Sun-Crowned (devotion to white 3, so not a creature) triggers on
// a life gain, and its summary names the counter without "put". With the
// switch the counter goes on a creature, Adeline first; without it every
// own pick kept the flat price and the first offer, Heliod itself, won.
func TestHeliodsCounterGoesOnAdelineNotOnHeliod(t *testing.T) {
	const id = "judged-3d3e5064-2213-s1"
	const pick = "target creature or enchantment you control targeting "
	if got := pickedLabel(t, DefaultConfig(), id); got != pick+"Adeline, Resplendent Cathar" {
		t.Fatalf("with CounterPickReadsSummary the counter went to %q, want Adeline", got)
	}
	off := DefaultConfig()
	off.CounterPickReadsSummary = false
	if got := pickedLabel(t, off, id); got != pick+"Heliod, Sun-Crowned" {
		t.Fatalf("without CounterPickReadsSummary the counter went to %q, want Heliod (the window as played)", got)
	}
}

// TestCounterSummaryWording: the summary form is read, and a summary that
// moves or removes a counter, or puts it on another player's creature, is
// not a counter pick.
func TestCounterSummaryWording(t *testing.T) {
	for text, want := range map[string]bool{
		"x|triggered|0|heliod, sun-crowned — a +1/+1 counter on target creature or enchantment|step0": true,
		"x|triggered|0|foo — two +1/+1 counters on up to one target creature|step0":                   true,
		"x|triggered|0|foo — remove a +1/+1 counter from target creature|step0":                       false,
		"x|triggered|0|foo — a -1/-1 counter on target creature|step0":                                false,
	} {
		if got := counterSummaryWording.MatchString(text); got != want {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
}

// TestCounterEachOfWording is Config.CounterPickReadsEachOf (#7431): the
// "each of up to N target creatures" form is read, and a removal or a
// -1/-1 counter in the same form is not.
func TestCounterEachOfWording(t *testing.T) {
	for text, want := range map[string]bool{
		"rishkar, peema renegade — put a +1/+1 counter on each of up to two target creatures":      true,
		"foo — put a +1/+1 counter on each of up to two other target creatures you control":        true,
		"foo — put two +1/+1 counters on each of up to three target creatures":                     true,
		"foo — put a -1/-1 counter on each of up to two target creatures":                          false,
		"foo — remove a +1/+1 counter from each of up to two target creatures":                     false,
		"foo — put a +1/+1 counter on target creature, then each of up to two target creatures fl": false,
	} {
		if got := counterPickEachWording.MatchString(text); got != want {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
}
