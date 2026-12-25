package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #8040: your flicker's end-step return of your exiled creature goes
// before your trigger that puts a counter on, or counts, each creature you
// control, so the returned creature gets the counter or is counted.
var (
	trig43Brokers = [2]string{"Brokers Ascendancy — put a +1/+1 counter on each creature you control and a loyalty counter on each planeswalker you control",
		"At the beginning of your end step, put a +1/+1 counter on each creature you control and a loyalty counter on each planeswalker you control."}
	trig43Dawnstrike = [2]string{"Dawnstrike Vanguard — put a +1/+1 counter on each other creature you control",
		"At the beginning of your end step, if you control two or more tapped creatures, put a +1/+1 counter on each creature you control other than this creature."}
	trig43Heedbonder = [2]string{"Alert Heedbonder — you gain 1 life for each creature you control with vigilance",
		"At the beginning of your end step, you gain 1 life for each creature you control with vigilance."}
	trig43Flickerwisp = [2]string{"Flickerwisp — return the exiled card", ""}
	trig43Ghostway    = [2]string{"Ghostway — return the exiled creatures", ""}
	trig43Interlude   = [2]string{"Eerie Interlude — return the exiled creatures", ""}
)

func TestSuggestTriggerOrderPutsYourFlickerReturnBeforeYourCounters(t *testing.T) {
	for _, c := range []struct {
		name          string
		grow, return_ [2]string
	}{
		{"Brokers Ascendancy, Flickerwisp", trig43Brokers, trig43Flickerwisp},
		{"Brokers Ascendancy, Ghostway", trig43Brokers, trig43Ghostway},
		{"Dawnstrike Vanguard, Ghostway", trig43Dawnstrike, trig43Ghostway},
		{"Dawnstrike Vanguard, Eerie Interlude", trig43Dawnstrike, trig43Interlude},
		{"Alert Heedbonder, Ghostway", trig43Heedbonder, trig43Ghostway},
	} {
		// The return given last (it would resolve after) is moved first.
		got, sorted := suggestFor(40, c.grow, c.return_)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s, return last: order %v (sorted %v), want the return first", c.name, got, sorted)
		}
		// Given first, it stays there.
		if got, _ := suggestFor(40, c.return_, c.grow); !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s, return first: order %v, want it kept", c.name, got)
		}
		why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(c.return_), traitsOf(c.grow)}, 40)
		if !strings.Contains(why, "your exiled creatures back before what counts or grows your creatures") {
			t.Errorf("%s: why %q does not name the rule", c.name, why)
		}
	}
}

// Left where they are: a return beside a sweep it would only feed, a
// return to a hand, and another player's return.
func TestSuggestTriggerOrderFlickerReturnLeavesTheseAlone(t *testing.T) {
	wrath := [2]string{"Hour of Revelation — destroy all nonland permanents",
		"At the beginning of your end step, destroy all creatures you control."}
	for _, c := range []struct {
		name string
		a, b [2]string
	}{
		{"a destroy of your creatures", trig43Ghostway, wrath},
		{"a return to its owner's hand", [2]string{"Sakashima — return it to its owner's hand", ""}, trig43Brokers},
		{"a return under its owner's control", [2]string{"Cosmic Intervention — return the exiled cards to the battlefield under their owners' control", ""}, trig43Brokers},
	} {
		if got, sorted := suggestFor(40, c.b, c.a); sorted {
			t.Errorf("%s: order %v, want the given order", c.name, got)
		}
	}
}
