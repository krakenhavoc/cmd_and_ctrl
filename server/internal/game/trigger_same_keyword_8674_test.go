package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_same_keyword_8674_test.go — #8674: two items of one ability that
// only give the same object the same keywords until end of turn are no
// conflict, and what the pair must share for that
// (sameKeywordOnOneSubject).

func TestSameKeywordOnOneSubjectNeedsOneAbilityOneControllerAndOneObject(t *testing.T) {
	f := newCondFixture(t)
	entered := uuid.New()
	grant := FootprintStep{Kind: FootprintKeywordOnSubject}
	item := func() *StackItem {
		it := f.item()
		it.Body = CatalogTriggeredBodyKey
		it.Label = "haste probe"
		it.Params.Ability = &AbilityRef{Key: "probe", Slot: AbilitySlotTriggered, Ref: "own:0", Name: "haste probe"}
		it.Trigger = &TriggerContext{
			Event:  Event{Kind: EventETB, CardID: entered},
			Object: &ObjectSnapshot{ID: entered, Epoch: 1},
		}
		return it
	}
	for _, c := range []struct {
		name   string
		change func(it *StackItem, a *triggerAccess)
		want   bool
	}{
		{"a copy of it", func(*StackItem, *triggerAccess) {}, true},
		{"another source", func(it *StackItem, _ *triggerAccess) { it.SourceCardID = uuid.New() }, true},
		{"another entering object", func(it *StackItem, _ *triggerAccess) {
			id := uuid.New()
			it.Trigger = &TriggerContext{Event: Event{Kind: EventETB, CardID: id}, Object: &ObjectSnapshot{ID: id, Epoch: 1}}
		}, false},
		{"the same card as a new object", func(it *StackItem, _ *triggerAccess) {
			it.Trigger = &TriggerContext{Event: Event{Kind: EventETB, CardID: entered}, Object: &ObjectSnapshot{ID: entered, Epoch: 2}}
		}, false},
		{"no snapshot", func(it *StackItem, _ *triggerAccess) {
			it.Trigger = &TriggerContext{Event: Event{Kind: EventETB, CardID: entered}}
		}, false},
		{"no trigger", func(it *StackItem, _ *triggerAccess) { it.Trigger = nil }, false},
		{"an attack by it", func(it *StackItem, _ *triggerAccess) {
			it.Trigger = &TriggerContext{Event: Event{Kind: EventAttack, CardID: entered}}
		}, false},
		{"a target", func(it *StackItem, _ *triggerAccess) {
			it.Targets = []TargetRef{{Kind: TargetCard, ID: entered}}
		}, false},
		{"another controller", func(it *StackItem, _ *triggerAccess) { it.Controller = f.opp.ID }, false},
		{"another ability", func(it *StackItem, _ *triggerAccess) { it.Params.Ability.Ref = "own:1" }, false},
		{"another label", func(it *StackItem, _ *triggerAccess) { it.Label = "menace probe" }, false},
		{"another body", func(it *StackItem, _ *triggerAccess) { it.Body = "probe" }, false},
		{"a second step", func(_ *StackItem, a *triggerAccess) { a.steps = []FootprintStep{grant, drawOne} }, false},
		{"another step", func(_ *StackItem, a *triggerAccess) { a.steps = []FootprintStep{{Kind: FootprintCounterOnSubject}} }, false},
		{"a you may", func(_ *StackItem, a *triggerAccess) { a.optional = true }, false},
	} {
		a, b := item(), item()
		aa, ba := triggerAccess{steps: []FootprintStep{grant}}, triggerAccess{steps: []FootprintStep{grant}}
		c.change(b, &ba)
		if got := sameKeywordOnOneSubject(a, b, &aa, &ba); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
		if got := sameKeywordOnOneSubject(b, a, &ba, &aa); got != c.want {
			t.Errorf("%s, the other way round: %v, want %v", c.name, got, c.want)
		}
	}
}

// Two grants on one declared attacker (two Frontier Warmongers' menace) are
// the same pair; on two attackers they aren't.
func TestSameKeywordOnOneSubjectOnAnAttack(t *testing.T) {
	f := newCondFixture(t)
	attacker := uuid.New()
	grant := FootprintStep{Kind: FootprintKeywordOnSubject}
	item := func(id uuid.UUID) *StackItem {
		it := f.item()
		it.Body = CatalogTriggeredBodyKey
		it.Label = "menace probe"
		it.Params.Ability = &AbilityRef{Key: "probe", Slot: AbilitySlotTriggered, Ref: "own:0", Name: "menace probe"}
		it.Trigger = &TriggerContext{Event: Event{Kind: EventAttack, CardID: id}}
		return it
	}
	aa, ba := triggerAccess{steps: []FootprintStep{grant}}, triggerAccess{steps: []FootprintStep{grant}}
	if !sameKeywordOnOneSubject(item(attacker), item(attacker), &aa, &ba) {
		t.Error("one attacker: false, want true")
	}
	if sameKeywordOnOneSubject(item(attacker), item(uuid.New()), &aa, &ba) {
		t.Error("two attackers: true, want false")
	}
	if sameKeywordOnOneSubject(item(uuid.Nil), item(uuid.Nil), &aa, &ba) {
		t.Error("no attacker named: true, want false")
	}
}
