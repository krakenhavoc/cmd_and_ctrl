package game

import (
	"testing"

	"github.com/google/uuid"
)

// caster_damage_by_power_8680_test.go — #8680: Gleeful Arsonist's
// FootprintDamageCaster with AmountFromSourcePower reads its source's power
// as it resolves, so it ties with a counter on the source, and the check
// refuses an item whose source is not the object it was.

func t8680Item(f condFixture, caster uuid.UUID, stamped bool) *StackItem {
	item := f.item()
	item.Trigger = &TriggerContext{Event: Event{Kind: EventCast, Actor: caster}}
	if stamped {
		c := findBattlefieldCard(f.g, f.src)
		item.SourceObject = ObjectRef{ID: f.src, Epoch: c.ObjectEpoch}
	}
	return item
}

func t8680Access(t *testing.T, f condFixture, item *StackItem, s FootprintStep, targets []uuid.UUID) (triggerAccess, bool) {
	t.Helper()
	a := newTriggerAccess(item.Controller)
	a.source = item.SourceCardID
	for _, id := range targets {
		a.reads[id] = true
	}
	if !f.g.addFootprintStepLocked(&a, item, s, targets) {
		return triggerAccess{}, false
	}
	f.g.markRulesLocked(&a)
	return a, true
}

func TestCasterDamageByPowerIsTheSourcesPower8680(t *testing.T) {
	f := newCondFixture(t)
	step := FootprintStep{Kind: FootprintDamageCaster, AmountFromSourcePower: true}
	a, ok := t8680Access(t, f, t8680Item(f, f.opp.ID, true), step, nil)
	if !ok {
		t.Fatal("refused a stamped item")
	}
	if a.lifeLoss[f.opp.ID] != 2 || !a.reads[f.src] {
		t.Errorf("loss %d, reads source %v; want 2 and true", a.lifeLoss[f.opp.ID], a.reads[f.src])
	}
	if _, ok := t8680Access(t, f, t8680Item(f, f.opp.ID, false), step, nil); ok {
		t.Error("described an item whose source object is unknown")
	}
	loses := FootprintStep{Kind: FootprintCasterLosesLife, AmountFromSourcePower: true}
	if _, ok := t8680Access(t, f, t8680Item(f, f.opp.ID, true), loses, nil); ok {
		t.Error("described a life loss by power, which no row declares")
	}
}

func TestCasterDamageByPowerTiesWithACounterOnTheSource8680(t *testing.T) {
	f := newCondFixture(t)
	step := FootprintStep{Kind: FootprintDamageCaster, AmountFromSourcePower: true}
	a, ok := t8680Access(t, f, t8680Item(f, f.opp.ID, true), step, nil)
	if !ok {
		t.Fatal("refused a stamped item")
	}
	counter := FootprintStep{Kind: FootprintCounterOnTargets, N: 1, Counter: CounterPlusOne}
	b, ok := t8680Access(t, f, f.item(), counter, []uuid.UUID{f.src})
	if !ok {
		t.Fatal("refused the counter")
	}
	if f.conflict(a, b) == "" {
		t.Error("a counter on the source beside its damage by power did not ask")
	}
	gain, ok := t8680Access(t, f, f.item(), FootprintStep{Kind: FootprintGainLife, N: 1}, nil)
	if !ok {
		t.Fatal("refused a life gain")
	}
	if w := f.conflict(a, gain); w != "" {
		t.Errorf("a life gain asked: %q", w)
	}
}
