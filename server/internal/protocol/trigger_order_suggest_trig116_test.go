package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// trigger_order_suggest_trig116_test.go — trig116 (#9100): a +1/+1
// counter that reaches the creature that entered resolves before damage
// dealt to that creature (Cathars' Crusade before Marauding Raptor). Before,
// no rule read the Raptor's "damage to it", and the suggestion kept the
// harvest order: the damage first, which kills a creature the counters
// would have saved.

var (
	trig116Crusade = [2]string{"Cathars' Crusade — a +1/+1 counter on each creature you control",
		"Whenever a creature you control enters, put a +1/+1 counter on each creature you control."}
	trig116Raptor = [2]string{"Marauding Raptor — 2 damage to the creature that entered; +2/+0 if it is a Dinosaur",
		"Whenever another creature you control enters, this creature deals 2 damage to it. If a Dinosaur is dealt damage this way, this creature gets +2/+0 until end of turn."}
	trig116Henge = [2]string{"The Great Henge — put a +1/+1 counter on it and draw a card",
		"Whenever a nontoken creature you control enters, put a +1/+1 counter on it and draw a card."}
)

func TestSuggestTriggerOrderCountersBeforeDamageToTheEnteringCreature(t *testing.T) {
	const rule = "counters on your creatures before damage to your entering creature"
	for _, tc := range []struct {
		name    string
		counter [2]string
	}{
		{"Cathars' Crusade", trig116Crusade},
		{"The Great Henge", trig116Henge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, batch := range [][][2]string{{trig116Raptor, tc.counter}, {tc.counter, trig116Raptor}} {
				got, _ := suggestFor(30, batch...)
				want := []int{1, 0}
				if batch[0] == tc.counter {
					want = []int{0, 1}
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("batch %q first: order %v, want the counter first (%v)", batch[0][0], got, want)
				}
				// The reason line reads the batch in the suggested order.
				traits := []TriggerTraits{TriggerTraitsOf(&StackItemView{Label: tc.counter[0], AbilityText: tc.counter[1]}, nil),
					TriggerTraitsOf(&StackItemView{Label: trig116Raptor[0], AbilityText: trig116Raptor[1]}, nil)}
				if why := TriggerOrderSuggestedWhy(traits, 30); !strings.Contains(why, rule) {
					t.Errorf("why %q, want it to name %q", why, rule)
				}
			}
		})
	}
}

// Under Panharmonicon and Yarok the batch holds three copies of each. The
// counters all go first, and the copies of each stay together.
func TestSuggestTriggerOrderDoubledCountersBeforeDoubledEnteringDamage(t *testing.T) {
	got, sorted := suggestFor(30, trig116Raptor, trig116Raptor, trig116Raptor, trig116Crusade, trig116Crusade, trig116Crusade)
	if !sorted || !reflect.DeepEqual(got, []int{3, 4, 5, 0, 1, 2}) {
		t.Errorf("order %v (sorted %v), want the three counters, then the three damages", got, sorted)
	}
}

// A counter that can't reach the creature that entered keeps its place:
// one on its own source (evolve), on a target, or on each other creature
// of a type. And damage to a creature anyone's entry triggers is not read
// as the controller's own.
func TestSuggestTriggerOrderEnteringDamageRuleNeedsBothSides(t *testing.T) {
	for _, tc := range []struct {
		name string
		a, b [2]string
	}{
		{"evolve", [2]string{"Evolve — Grizzly Bears entered", ""}, trig116Raptor},
		{"a counter on a target", [2]string{"Ainok Bond-Kin — a +1/+1 counter on target creature",
			"Whenever a creature you control enters, put a +1/+1 counter on target creature."}, trig116Raptor},
		{"each other Elf", [2]string{"Elf Probe — a +1/+1 counter on each other Elf you control",
			"Whenever a creature you control enters, put a +1/+1 counter on each other Elf you control."}, trig116Raptor},
		{"anyone's creature", trig116Crusade, [2]string{"Pinger Probe — 1 damage to that creature",
			"Whenever a creature enters, this creature deals 1 damage to that creature."}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, _ := suggestFor(30, tc.b, tc.a); !reflect.DeepEqual(got, []int{0, 1}) {
				t.Errorf("order %v, want the batch kept", got)
			}
			traits := []TriggerTraits{TriggerTraitsOf(&StackItemView{Label: tc.a[0], AbilityText: tc.a[1]}, nil),
				TriggerTraitsOf(&StackItemView{Label: tc.b[0], AbilityText: tc.b[1]}, nil)}
			if why := TriggerOrderSuggestedWhy(traits, 30); strings.Contains(why, "entering creature") {
				t.Errorf("why %q names the entering-damage rule", why)
			}
		})
	}
}
