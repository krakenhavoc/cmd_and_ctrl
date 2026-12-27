package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_pumps_commute_8683_test.go — #8683: two items made only of
// positive pumps don't tie on a creature they both pump. Anything else
// either item does to it, or reads of it, keeps the tie.
func TestPumpsCommuteOnlyForPumpOnlyItems(t *testing.T) {
	id := uuid.New()
	pump := func(kind FootprintKind) *triggerAccess {
		a := newTriggerAccess(uuid.New())
		a.steps = []FootprintStep{{Kind: kind, N: 1}}
		a.pumped[id] = true
		a.writes[id] = true
		a.reads[id] = true
		return &a
	}
	for _, k := range []FootprintKind{FootprintPumpSource, FootprintPumpObject, FootprintPumpOtherAttackers} {
		if !pumpsCommuteOn(pump(k), pump(FootprintPumpOtherAttackers), id) {
			t.Errorf("%s beside battle cry's pump: a tie", k)
		}
	}
	for name, b := range map[string]func() *triggerAccess{
		"a doubled power": func() *triggerAccess { return pump(FootprintDoubleSourcePower) },
		"a pump and a counter": func() *triggerAccess {
			a := pump(FootprintPumpSource)
			a.steps = append(a.steps, FootprintStep{Kind: FootprintCounterOnSource, N: 1})
			a.countersOn[id] = true
			return a
		},
		"a pump of a rules-bearing creature": func() *triggerAccess {
			a := pump(FootprintPumpSource)
			a.rules = true
			return a
		},
		"no steps": func() *triggerAccess {
			a := pump(FootprintPumpSource)
			a.steps = nil
			return a
		},
		"another creature pumped": func() *triggerAccess {
			a := pump(FootprintPumpSource)
			delete(a.pumped, id)
			return a
		},
	} {
		if pumpsCommuteOn(pump(FootprintPumpOtherAttackers), b(), id) {
			t.Errorf("battle cry's pump beside %s: no tie", name)
		}
	}
}

// #8709: two items made only of +1/+1 counters don't tie on a permanent
// they both put one on. Any other step, another kind of counter, or a
// rules-bearing permanent keeps the tie.
func TestPlusCountersCommuteOnlyForPlusCounterOnlyItems(t *testing.T) {
	id := uuid.New()
	counter := func(kind FootprintKind) *triggerAccess {
		a := newTriggerAccess(uuid.New())
		a.steps = []FootprintStep{{Kind: kind, N: 1, Counter: CounterPlusOne}}
		a.writes[id] = true
		a.reads[id] = true
		return &a
	}
	for _, k := range []FootprintKind{FootprintCounterOnSource, FootprintCounterOnEachCreature, FootprintCounterOnEachSubtype, FootprintCounterOnTargets} {
		if !plusCountersCommuteOn(counter(k), counter(FootprintCounterOnEachCreature), id) {
			t.Errorf("%s beside a counter on each creature: a tie", k)
		}
	}
	thatMany := counter(FootprintCounterOnSource)
	thatMany.steps[0] = FootprintStep{Kind: FootprintCounterOnSource, Counter: CounterPlusOne, AmountFromEvent: true}
	if !plusCountersCommuteOn(thatMany, counter(FootprintCounterOnEachCreature), id) {
		t.Error("that many +1/+1 counters beside a counter on each creature: a tie")
	}
	for name, b := range map[string]func() *triggerAccess{
		"a -1/-1 counter": func() *triggerAccess {
			a := counter(FootprintCounterOnTargets)
			a.steps[0].Counter = CounterMinusOne
			return a
		},
		"a counter and a draw": func() *triggerAccess {
			a := counter(FootprintCounterOnSource)
			a.steps = append(a.steps, FootprintStep{Kind: FootprintDraw, N: 1})
			return a
		},
		"a doubling": func() *triggerAccess { return counter(FootprintDoubleCountersOnSource) },
		// #8726: "that many" counters still count as +1/+1 counters, but
		// a zero N declared without the event amount is no step.
		"a counter of no size": func() *triggerAccess {
			a := counter(FootprintCounterOnSource)
			a.steps[0].N = 0
			return a
		},
		"a rules-bearing permanent": func() *triggerAccess {
			a := counter(FootprintCounterOnSource)
			a.rules = true
			return a
		},
		"another permanent": func() *triggerAccess {
			a := counter(FootprintCounterOnSource)
			delete(a.writes, id)
			return a
		},
	} {
		if plusCountersCommuteOn(counter(FootprintCounterOnEachCreature), b(), id) {
			t.Errorf("a counter on each creature beside %s: no tie", name)
		}
	}
}
