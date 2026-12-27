package game

import (
	"testing"

	"github.com/google/uuid"
)

// lifegain_footprints_8817_test.go — #8817: the sets two of its rows read
// by type (Blech's "each Pest, Bat, Insect, Snake, and Spider you control",
// The Destined White Mage's full party) conflict with what can change
// them, and with nothing else.

func t8817Token(typeLine string, changeling bool) FootprintStep {
	c := Card{TypeLine: "Token " + typeLine}
	if changeling {
		c.Keywords = []string{"Changeling"}
	}
	return FootprintTokenStep(FootprintCreateToken, 1, c)
}

// t8817Conflict asks both ways for an item of mine with step beside one
// with other, each with target as its one target.
func t8817Conflict(t *testing.T, f condFixture, target uuid.UUID, step, other FootprintStep, tweak func(*triggerAccess)) TriggerOrderReason {
	t.Helper()
	build := func(s FootprintStep, id uuid.UUID) triggerAccess {
		item := f.item()
		a := newTriggerAccess(item.Controller)
		a.source = item.SourceCardID
		a.steps = []FootprintStep{s}
		if !f.g.addFootprintStepLocked(&a, item, s, []uuid.UUID{id}) {
			t.Fatalf("the check refused %+v", s)
		}
		return a
	}
	a, b := build(step, target), build(other, target)
	if tweak != nil {
		tweak(&b)
	}
	return f.conflict(a, b)
}

func TestASetReadByTypeConflictsWithWhatCanChangeIt8817(t *testing.T) {
	pests := FootprintStep{Kind: FootprintCounterOnEachPermanentOfSubtypes, N: 1, Counter: CounterPlusOne,
		Subtypes: []string{"Pest", "Bat", "Insect", "Snake", "Spider"}}
	party := FootprintStep{Kind: FootprintCounterOnTargets, N: 1, FullPartyN: 3, Counter: CounterPlusOne}
	plain := FootprintStep{Kind: FootprintCounterOnTargets, N: 1, Counter: CounterPlusOne}
	gain := FootprintStep{Kind: FootprintGainLife, N: 1}
	control := func(a *triggerAccess) { a.emit(EventControlChanged) }
	types := func(a *triggerAccess) { a.grantsTypes = true }
	leaves := func(a *triggerAccess) { a.emit(EventLTB) }
	for _, c := range []struct {
		name        string
		step, other FootprintStep
		tweak       func(*triggerAccess)
		asks        bool
	}{
		{"pests, an Insect token", pests, t8817Token("Creature — Insect", false), nil, true},
		{"pests, a noncreature Spider token", pests, t8817Token("Artifact — Spider", false), nil, true},
		{"pests, a changeling token", pests, t8817Token("Creature — Shapeshifter", true), nil, true},
		{"pests, a Cat token", pests, t8817Token("Creature — Cat", false), nil, false},
		{"pests, a Treasure token", pests, t8817Token("Artifact — Treasure", false), nil, false},
		{"pests, a counter on a target", pests, plain, nil, false},
		{"pests, a life gain", pests, gain, nil, false},
		{"pests, a control change", pests, gain, control, true},
		{"pests, a type given", pests, gain, types, true},
		{"party, a Wizard token", party, t8817Token("Creature — Human Wizard", false), nil, true},
		{"party, a changeling token", party, t8817Token("Creature — Shapeshifter", true), nil, true},
		{"party, a Cat token", party, t8817Token("Creature — Cat", false), nil, false},
		{"party, a counter on the same target", party, plain, nil, false},
		{"party, another party count", party, party, nil, false},
		{"party, a life gain", party, gain, nil, false},
		{"party, a permanent leaving", party, gain, leaves, true},
		{"party, a control change", party, gain, control, true},
		{"party, a type given", party, gain, types, true},
		{"a plain counter, a Wizard token", plain, t8817Token("Creature — Human Wizard", false), nil, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newCondFixture(t)
			bear := pushBattlefieldForTest(f.g, f.me.ID, "Bear", "Creature — Bear", "")
			if got := t8817Conflict(t, f, bear, c.step, c.other, c.tweak); (got != "") != c.asks {
				t.Errorf("conflict %q, want one: %v", got, c.asks)
			}
		})
	}
}

// A player who can lose the game as the batch resolves takes what they own
// with them (CR 800.4a), so a set that counts it is not the same after.
func TestASetReadByTypeAsksWhenItsMemberCanLeaveWithItsOwner8817(t *testing.T) {
	f := newCondFixture(t)
	drain := f.mustAccess(t, FootprintStep{Kind: FootprintLoseLifeEachOpponent, N: 1})
	party := f.mustAccess(t, FootprintStep{Kind: FootprintCounterOnTargets, N: 1, FullPartyN: 3, Counter: CounterPlusOne})
	statics := func() layerStatics { return f.g.layerStaticsLocked() }
	out := map[uuid.UUID]bool{f.opp.ID: true}
	if w := f.g.countedTypesConflictLocked(&drain, &party, out, statics); w.reason != "" {
		t.Errorf("nothing of theirs is in the set: %q", w.reason)
	}
	f.g.Battlefield.PushTop(Card{InstanceID: uuid.New(), Name: "Borrowed Wizard", TypeLine: "Creature — Wizard", Owner: f.opp.ID, Controller: f.me.ID})
	if w := f.g.countedTypesConflictLocked(&drain, &party, out, statics); w.reason != TriggerOrderReasonElimination {
		t.Errorf("reason %q, want %q", w.reason, TriggerOrderReasonElimination)
	}
}

// Only indestructible is read past beside a +1/+1 counter: hexproof would
// change whether the object is a legal target for the other item.
func TestOnlyIndestructibleIsSparedBesideACounter8817(t *testing.T) {
	for _, c := range []struct {
		keywords []string
		want     bool
	}{
		{[]string{"indestructible"}, true},
		{[]string{"hexproof"}, false},
		{[]string{"indestructible", "protection from white"}, false},
		{nil, false},
	} {
		if got := sparesPlusCounters(FootprintStep{Kind: FootprintGrantTargets, Keywords: c.keywords}); got != c.want {
			t.Errorf("%v: %v, want %v", c.keywords, got, c.want)
		}
	}
}

// A malformed step leaves its item undescribed, so it asks.
func TestTheNewStepsRefuseWhatTheyCannotDescribe8817(t *testing.T) {
	f := newCondFixture(t)
	for name, s := range map[string]FootprintStep{
		"no subtypes":            {Kind: FootprintCounterOnEachPermanentOfSubtypes, N: 1, Counter: CounterPlusOne},
		"a -1/-1 counter":        {Kind: FootprintCounterOnEachPermanentOfSubtypes, N: 1, Counter: CounterMinusOne, Subtypes: []string{"Pest"}},
		"no threshold":           {Kind: FootprintCountersOnSourceThenUntap, Counter: "ribbon"},
		"a counter a rule reads": {Kind: FootprintCountersOnSourceThenUntap, N: 3, Counter: CounterPlusOne},
		"a party of stuns":       {Kind: FootprintCounterOnTargets, N: 1, FullPartyN: 3, Counter: CounterStun},
	} {
		if _, ok := f.access(t, s); ok {
			t.Errorf("%s was accepted", name)
		}
	}
}
