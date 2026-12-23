package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// The trig21 audit's #7415 batches (lockstep heuristic games on
// feat/trig21-1, typal cube table Y3, seed 820306, turns 6 and 7).
// Labels are the engine's, ability texts the printed lines.

var (
	trig22Kolaghan = [2]string{"Kolaghan — creatures you control get +1/+0 until end of turn",
		"Whenever a Dragon you control attacks, creatures you control get +1/+0 until end of turn."}
	trig22Scalestorm = [2]string{"Scalestorm Summoner — create a 3/1 red Dinosaur if you control a creature with power 4 or greater",
		"Whenever this creature attacks, create a 3/1 red Dinosaur creature token if you control a creature with power 4 or greater."}
)

// #7415: Scalestorm Summoner's "if you control a creature with power 4
// or greater" follows the effect, so it is no intervening "if" (CR
// 603.4): it is checked as the trigger resolves (CR 608.2h). Kolaghan's
// +1/+0 first can make it true; the Dinosaur it makes isn't attacking,
// so the +1/+0 on it does nothing this combat.
func TestSuggestTriggerOrderPumpBeforeAControlsPowerCheck(t *testing.T) {
	if tr := traitsOf(trig22Scalestorm); !tr.ReadsPowerAtLeast {
		t.Errorf("Scalestorm: ReadsPowerAtLeast false, traits %+v", tr)
	}
	got, sorted := suggestFor(20, trig22Scalestorm, trig22Kolaghan)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v), want Kolaghan (1) first; traits %+v / %+v",
			got, sorted, traitsOf(trig22Scalestorm), traitsOf(trig22Kolaghan))
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(trig22Kolaghan), traitsOf(trig22Scalestorm)}, 20); !strings.Contains(why, "pumps before what reads power") {
		t.Errorf("why %q", why)
	}
	// Already in that order: kept, and two Kolaghan triggers (turn 7)
	// both go first.
	if got, _ := suggestFor(20, trig22Kolaghan, trig22Scalestorm); !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("Kolaghan first: order %v", got)
	}
	if got, _ := suggestFor(20, trig22Scalestorm, trig22Kolaghan, trig22Kolaghan); got[2] != 0 {
		t.Errorf("two Kolaghans: order %v, want the Summoner last", got)
	}
	// An intervening "if" right after the trigger condition (Ferocious)
	// was already true when the ability triggered (CR 603.4): no power
	// read, no reorder.
	ferocious := [2]string{"Ferocious — draw a card",
		"Ferocious — Whenever this creature attacks, if you control a creature with power 4 or greater, draw a card."}
	if tr := traitsOf(ferocious); tr.ReadsPowerAtLeast {
		t.Errorf("Ferocious intervening if: ReadsPowerAtLeast true")
	}
	if got, sorted := suggestFor(20, ferocious, trig22Kolaghan); sorted {
		t.Errorf("Ferocious and Kolaghan: reordered to %v", got)
	}
	// The same after an ability word and "At the beginning".
	rabbit := [2]string{"Nasty Little Rabbit — put a +1/+1 counter on this creature",
		"Ferocious — At the beginning of combat on your turn, if you control a creature with power 4 or greater, put a +1/+1 counter on this creature."}
	if tr := traitsOf(rabbit); tr.ReadsPowerAtLeast {
		t.Errorf("Nasty Little Rabbit's intervening if: ReadsPowerAtLeast true")
	}
}
