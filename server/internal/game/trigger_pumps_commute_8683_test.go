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
