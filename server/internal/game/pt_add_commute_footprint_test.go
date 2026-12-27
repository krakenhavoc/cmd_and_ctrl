package game

import (
	"testing"

	"github.com/google/uuid"
)

// #8722: a pump and a +1/+1 counter, with steps that touch only players
// beside them, add to one creature the same in either order. A -1/-1
// counter, a power read or a step that reaches a permanent does not.
func TestPTAddsCommuteOnlyForPTAddOnlyItems(t *testing.T) {
	id := uuid.New()
	item := func(steps ...FootprintStep) *triggerAccess {
		a := newTriggerAccess(uuid.New())
		a.steps = steps
		a.writes[id] = true
		a.reads[id] = true
		return &a
	}
	counter := FootprintStep{Kind: FootprintCounterOnEachCreature, N: 1, Counter: CounterPlusOne}
	for name, b := range map[string]*triggerAccess{
		"a pump":                             item(FootprintStep{Kind: FootprintPumpSource}),
		"a counter on the entering creature": item(FootprintStep{Kind: FootprintCounterOnSubject, N: 1, Counter: CounterPlusOne}, FootprintStep{Kind: FootprintDraw, N: 1}),
		"a counter and a printed gain":       item(FootprintStep{Kind: FootprintCounterOnSource, N: 1, Counter: CounterPlusOne}, FootprintStep{Kind: FootprintGainLife, N: 2}),
	} {
		if !ptAddsCommuteOn(item(counter), b, id) {
			t.Errorf("a counter on each creature beside %s: a tie", name)
		}
	}
	for name, b := range map[string]*triggerAccess{
		"a -1/-1 counter":             item(FootprintStep{Kind: FootprintCounterOnTargets, N: 1, Counter: CounterMinusOne}),
		"a doubled power":             item(FootprintStep{Kind: FootprintDoubleSourcePower}),
		"a gain read off the subject": item(FootprintStep{Kind: FootprintPumpSource}, FootprintStep{Kind: FootprintGainLife, AmountFromSubject: true}),
		"only a draw":                 item(FootprintStep{Kind: FootprintDraw, N: 1}),
		"damage to the creature":      item(FootprintStep{Kind: FootprintDamageSubject, N: 2}),
	} {
		if ptAddsCommuteOn(item(counter), b, id) {
			t.Errorf("a counter on each creature beside %s: no tie", name)
		}
	}
	dmg := func(s FootprintStep) *triggerAccess {
		a := newTriggerAccess(uuid.New())
		a.source = id
		a.steps = []FootprintStep{s}
		a.reads[id] = true
		return &a
	}
	if !fixedDamageOnlyAccess(dmg(FootprintStep{Kind: FootprintDamageEachOpponent, N: 1})) {
		t.Error("1 damage to each opponent: not fixed damage")
	}
	if fixedDamageOnlyAccess(dmg(FootprintStep{Kind: FootprintDamageEachOpponent, AmountFromSourcePower: true})) {
		t.Error("damage equal to the source's power: read as fixed")
	}
}
