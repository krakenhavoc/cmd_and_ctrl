package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_condition_entered_subtype_8724_test.go — #8724: Oran-Rief
// Hydra's "If that land is a Forest" (FootprintCondEnteredSubtype) reads
// the land its triggering event names. A step that writes that land ties
// with it; a gain or a token beside it does not, and the condition reads
// the board only while a static can change subtypes.
func TestTheEnteredSubtypeConditionReadsTheEnteredObject(t *testing.T) {
	f := newCondFixture(t)
	land := uuid.New()
	f.g.Battlefield.PushTop(Card{
		InstanceID: land, Name: "Forest", TypeLine: "Basic Land — Forest",
		Owner: f.me.ID, Controller: f.me.ID,
	})
	item := f.item()
	item.Trigger = &TriggerContext{Event: Event{Kind: EventETB, CardID: land, Actor: f.me.ID}}
	a := newTriggerAccess(item.Controller)
	a.source = item.SourceCardID
	for _, s := range []FootprintStep{cond(FootprintCondEnteredSubtype, 0), {Kind: FootprintCounterOnSource, N: 2, Counter: CounterPlusOne}} {
		if !f.g.addFootprintStepLocked(&a, item, s, nil) {
			t.Fatalf("the check refused %+v", s)
		}
	}
	f.g.markRulesLocked(&a)
	if !a.reads[land] || !a.ownReads || a.boardReads {
		t.Fatalf("the condition reads the entered land and its own event, not the board: %+v", a)
	}
	for _, step := range []FootprintStep{gainOne, {Kind: FootprintCreateToken, N: 1}} {
		if r := f.conflict(a, f.mustAccess(t, step)); r != "" {
			t.Errorf("%s beside it conflicts under %q", step.Kind, r)
		}
	}
	f.src = land
	if r := f.conflict(a, f.mustAccess(t, FootprintStep{Kind: FootprintCounterOnSource, N: 1, Counter: CounterPlusOne})); r == "" {
		t.Error("a counter on the entered land doesn't conflict")
	}

	// With no triggering event there is nothing to read: refused.
	b := newTriggerAccess(f.me.ID)
	if f.g.addFootprintStepLocked(&b, f.item(), cond(FootprintCondEnteredSubtype, 0), nil) {
		t.Error("the condition was declared with no triggering event")
	}
}
