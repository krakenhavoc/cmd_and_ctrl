package protocol

import (
	"strings"
	"testing"
)

// The trigaudit12 audit (352 lockstep games on develop a9711da6d with
// feat/trigaudit11-1, seeds 600000 + 100 × table + game).

// #7376: End-Raze Forerunners' "other creatures you control get +2/+2"
// resolved before the evolve trigger its own entering caused (seed
// 601012, turn 11, table M10). Evolve compares the creature that entered
// with the evolving creature as it resolves (CR 702.100a, an intervening
// "if", CR 603.4). The pump spares End-Raze, so it turned Pollywog
// Prodigy's 6/8 into 8/10 against End-Raze's 7/7 and evolve did nothing.
// Evolve first is never worse: the pump lands after it either way.
// Ridgescale Tusker's "+1/+1 counter on each other creature you control"
// tips the comparison the same way. A team pump that reaches the
// entering creature too, or one whose source is not the creature that
// entered, leaves the comparison as it is, and keeps its place.
func TestSuggestTriggerOrderEvolveBeforeTheEnteringCreaturesOwnTeamBoost(t *testing.T) {
	endRaze := [3]string{"End-Raze Forerunners — other creatures you control get +2/+2 and gain vigilance and trample until end of turn",
		"When this creature enters, other creatures you control get +2/+2 and gain vigilance and trample until end of turn.", "endraze"}
	evolveEndRaze := [3]string{"Evolve — End-Raze Forerunners entered", "", "pollywog"}
	tusker := [3]string{"Ridgescale Tusker — put a +1/+1 counter on each other creature you control",
		"When this creature enters, put a +1/+1 counter on each other creature you control.", "tusker"}
	evolveTusker := [3]string{"Evolve — Ridgescale Tusker entered", "", "pollywog"}

	for _, tc := range []struct {
		name  string
		batch [][3]string
	}{
		{"the audit's batch", [][3]string{endRaze, evolveEndRaze}},
		{"End-Raze's label only", [][3]string{{endRaze[0], "", "endraze"}, evolveEndRaze}},
		{"Ridgescale Tusker's counters", [][3]string{tusker, evolveTusker}},
	} {
		got, sorted, traits := suggestForSources(20, tc.batch...)
		if !sorted || position(got, 1) > position(got, 0) {
			t.Errorf("%s: got %v (sorted %v); want evolve (1) before the boost (0); traits %+v / %+v",
				tc.name, got, sorted, traits[0], traits[1])
		}
	}
	// The reason line is read off the batch in its suggested order.
	ordered := []TriggerTraits{traitsOf([2]string{evolveEndRaze[0], ""}), traitsOf([2]string{endRaze[0], endRaze[1]})}
	if why := TriggerOrderSuggestedWhy(ordered, 20); !strings.Contains(why, "evolve before a boost of the others") {
		t.Errorf("the audit's batch: reason %q", why)
	}

	// End-Raze's pump and an evolve for another creature that entered:
	// both creatures get +2/+2, so the comparison is the same.
	evolveBear := [3]string{"Evolve — Grizzly Bears entered", "", "pollywog"}
	if got, sorted, _ := suggestForSources(20, endRaze, evolveBear); sorted {
		t.Errorf("End-Raze and an evolve for Grizzly Bears: reordered to %v", got)
	}
	// Master of Pearls' "creatures you control get +2/+2" reaches the
	// creature that entered too.
	pearls := [3]string{"Master of Pearls — creatures you control get +2/+2 until end of turn",
		"When this creature is turned face up, creatures you control get +2/+2 until end of turn.", "pearls"}
	evolvePearls := [3]string{"Evolve — Master of Pearls entered", "", "pollywog"}
	if got, sorted, _ := suggestForSources(20, pearls, evolvePearls); sorted {
		t.Errorf("Master of Pearls and its evolve: reordered to %v", got)
	}
}
