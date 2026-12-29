package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_same_tap_8578_test.go — #8578: two items of one ability that
// only tap the same target are no conflict (CR 701.26a), and what the
// pair must share for that (sameTapOfOneTarget).

func TestSameTapOfOneTargetNeedsOneAbilityOneControllerAndOneTarget(t *testing.T) {
	f := newCondFixture(t)
	theirs, other := uuid.New(), uuid.New()
	tap := FootprintStep{Kind: FootprintTapTargets}
	item := func() *StackItem {
		it := f.item()
		it.Body = CatalogTriggeredBodyKey
		it.Label = "tap probe"
		it.Params.Ability = &AbilityRef{Key: "probe", Slot: AbilitySlotTriggered, Ref: "own:0", Name: "tap probe"}
		it.Targets = []TargetRef{{Kind: TargetCard, ID: theirs}}
		return it
	}
	for _, c := range []struct {
		name   string
		change func(it *StackItem, a *triggerAccess)
		want   bool
	}{
		{"a copy of it", func(*StackItem, *triggerAccess) {}, true},
		{"another source", func(it *StackItem, _ *triggerAccess) { it.SourceCardID = uuid.New() }, true},
		{"another target", func(it *StackItem, _ *triggerAccess) { it.Targets[0].ID = other }, false},
		{"a second target", func(it *StackItem, _ *triggerAccess) {
			it.Targets = append(it.Targets, TargetRef{Kind: TargetCard, ID: other})
		}, false},
		{"no target", func(it *StackItem, _ *triggerAccess) { it.Targets = nil }, false},
		{"another controller", func(it *StackItem, _ *triggerAccess) { it.Controller = f.opp.ID }, false},
		{"another ability", func(it *StackItem, _ *triggerAccess) { it.Params.Ability.Ref = "own:1" }, false},
		{"another body", func(it *StackItem, _ *triggerAccess) { it.Body = "probe" }, false},
		{"a second step", func(_ *StackItem, a *triggerAccess) { a.steps = []FootprintStep{tap, drawOne} }, false},
		{"another step", func(_ *StackItem, a *triggerAccess) { a.steps = []FootprintStep{{Kind: FootprintDestroyTargets}} }, false},
		// #9892: Fear of Sleep Paralysis' tap and stun counter: true on
		// both (below), false beside a plain tap.
		{"a tap and a stun counter", func(_ *StackItem, a *triggerAccess) {
			a.steps = []FootprintStep{tap, {Kind: FootprintCounterOnTargets, N: 1, Counter: CounterStun}}
		}, false},
		{"a tap and a counter read off the board", func(_ *StackItem, a *triggerAccess) {
			a.steps = []FootprintStep{tap, {Kind: FootprintCounterOnTargets, Counter: CounterStun, AmountFromSpeed: true}}
		}, false},
		{"a counter, then a tap", func(_ *StackItem, a *triggerAccess) {
			a.steps = []FootprintStep{{Kind: FootprintCounterOnTargets, N: 1, Counter: CounterStun}, tap}
		}, false},
		{"a you may", func(_ *StackItem, a *triggerAccess) { a.optional = true }, false},
	} {
		a, b := item(), item()
		aa, ba := triggerAccess{steps: []FootprintStep{tap}}, triggerAccess{steps: []FootprintStep{tap}}
		c.change(b, &ba)
		if got := sameTapOfOneTarget(a, b, &aa, &ba); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
		if c.name == "a second target" {
			// Refused even when both items have the same two.
			a.Targets = b.Targets
			if sameTapOfOneTarget(a, b, &aa, &ba) {
				t.Error("the same two targets: true, want false")
			}
		}
		if got := sameTapOfOneTarget(b, a, &ba, &aa); got != c.want {
			t.Errorf("%s, the other way round: %v, want %v", c.name, got, c.want)
		}
		if c.name == "a tap and a stun counter" {
			c.change(a, &aa)
			if !sameTapOfOneTarget(a, b, &aa, &ba) {
				t.Error("a tap and a stun counter on both: false, want true")
			}
		}
	}
}

// Beside anything else that touches the target, a tap still ties on it.
func TestATapStillTiesWithAnotherItemOnItsTarget(t *testing.T) {
	f := newCondFixture(t)
	theirs := uuid.New()
	f.g.Battlefield.PushTop(Card{
		InstanceID: theirs, Name: "Theirs", TypeLine: "Creature — Test",
		Power: 2, Toughness: 2, Owner: f.opp.ID, Controller: f.opp.ID,
	})
	access := func(s FootprintStep) triggerAccess {
		it := f.item()
		a := newTriggerAccess(it.Controller)
		a.source = it.SourceCardID
		if !f.g.addFootprintStepLocked(&a, it, s, []uuid.UUID{theirs}) {
			t.Fatalf("the check refused %+v", s)
		}
		f.g.markRulesLocked(&a)
		a.steps = []FootprintStep{s}
		return a
	}
	tap := access(FootprintStep{Kind: FootprintTapTargets})
	for _, s := range []FootprintStep{
		{Kind: FootprintDestroyTargets},
		{Kind: FootprintExileTargets},
		{Kind: FootprintCounterOnTargets, N: 1, Counter: CounterPlusOne},
	} {
		if r := f.conflict(tap, access(s)); r != TriggerOrderReasonObjectTie {
			t.Errorf("a tap beside %s of its target: %q, want %q", s.Kind, r, TriggerOrderReasonObjectTie)
		}
	}
	reads := newTriggerAccess(f.me.ID)
	reads.reads[theirs] = true
	if r := f.conflict(tap, reads); r != TriggerOrderReasonObjectTie {
		t.Errorf("a tap beside an item that reads its target: %q, want %q", r, TriggerOrderReasonObjectTie)
	}
}
