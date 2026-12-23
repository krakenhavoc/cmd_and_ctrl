package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// trigger_order_suggest_mixed16_test.go — #7376. Evolve compares the
// creature that entered with the evolving creature as it resolves (CR
// 702.100a, an intervening "if", CR 603.4). End-Raze Forerunners' own
// "other creatures you control get +2/+2" spares End-Raze, so resolving
// it first grows only the evolving creature: Pollywog Prodigy at 8/10
// against a 7/7 does not evolve (trigaudit12, seed 601012, turn 11). The
// pre-sort now puts evolve first. A team pump that also reaches the
// creature that entered changes nothing evolve compares, so it keeps its
// place.

var (
	endRazePump = [3]string{"End-Raze Forerunners — other creatures you control get +2/+2 and gain vigilance and trample until end of turn",
		"When this creature enters, other creatures you control get +2/+2 and gain vigilance and trample until end of turn.", "end-raze"}
	prodigyEvolve = [3]string{"Evolve — End-Raze Forerunners entered", "", "prodigy"}
)

func TestSuggestTriggerOrderEvolveBeforeTheEnteringCreaturesPumpOfTheOthers(t *testing.T) {
	got, sorted, traits := suggestForSources(30, endRazePump, prodigyEvolve)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v), want evolve before End-Raze Forerunners' pump of the other creatures", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traits[1], traits[0]}, 30); !strings.Contains(why, "evolve before the entering creature's boost of the others") {
		t.Errorf("why %q does not name the rule", why)
	}
	if got, sorted, _ := suggestForSources(30, prodigyEvolve, endRazePump); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): evolve was first and must stay first", got, sorted)
	}
}

// The counters form: "put a +1/+1 counter on each other creature you
// control" from the creature that entered.
func TestSuggestTriggerOrderEvolveBeforeTheEnteringCreaturesCountersOnTheOthers(t *testing.T) {
	counters := [3]string{"Herd Leader — put a +1/+1 counter on each other creature you control",
		"When this creature enters, put a +1/+1 counter on each other creature you control.", "leader"}
	evolve := [3]string{"Evolve — Herd Leader entered", "", "evolver"}
	if got, sorted, _ := suggestForSources(30, counters, evolve); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("order %v (sorted %v), want evolve before the entering creature's counters on the others", got, sorted)
	}
}

// A pump of "other creatures" from a creature that did not enter reaches
// both creatures evolve compares, and a team pump from the creature that
// entered reaches it too: neither is moved behind evolve.
func TestSuggestTriggerOrderEvolveLeavesAPumpThatReachesBoth(t *testing.T) {
	anthem := [3]string{"Rally Captain — other creatures you control get +1/+1 until end of turn",
		"Whenever another creature you control enters, other creatures you control get +1/+1 until end of turn.", "captain"}
	if got, sorted, _ := suggestForSources(30, anthem, prodigyEvolve); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): a pump from another creature reaches both, want the batch kept", got, sorted)
	}
	team := [3]string{"End-Raze Forerunners — creatures you control get +2/+2 until end of turn",
		"When this creature enters, creatures you control get +2/+2 until end of turn.", "end-raze"}
	if got, sorted, _ := suggestForSources(30, team, prodigyEvolve); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): a team pump reaches the creature that entered too, want the batch kept", got, sorted)
	}
}
