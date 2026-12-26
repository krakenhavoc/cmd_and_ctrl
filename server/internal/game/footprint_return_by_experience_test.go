package game

import (
	"testing"

	"github.com/google/uuid"
)

// footprint_return_by_experience_test.go — #8581: Meren of Clan Nel
// Toth's end-step return (FootprintReturnTargetByExperience) and
// Mycosynthwave's next-spell promise (FootprintNextSpellPromise), read
// against what can and can't change them.

func (f condFixture) graveyardCreature(mv string) uuid.UUID {
	id := uuid.New()
	f.me.Graveyard.PushTop(Card{InstanceID: id, Name: "Graveyard Bear", TypeLine: "Creature — Bear", ManaCost: mv, Power: 2, Toughness: 2, Owner: f.me.ID, Controller: f.me.ID})
	return id
}

func (f condFixture) targetedAccess(t *testing.T, targets []uuid.UUID, steps ...FootprintStep) triggerAccess {
	t.Helper()
	item := f.item()
	a := newTriggerAccess(item.Controller)
	a.source = item.SourceCardID
	for _, id := range targets {
		a.reads[id] = true
	}
	for _, s := range steps {
		if !f.g.addFootprintStepLocked(&a, item, s, targets) {
			t.Fatalf("the check refused %+v", steps)
		}
	}
	f.g.markRulesLocked(&a)
	return a
}

func TestReturnByExperienceGoesWhereTheCountersSendIt(t *testing.T) {
	ret := FootprintStep{Kind: FootprintReturnTargetByExperience}
	for _, c := range []struct {
		exp     int
		entered bool
	}{{0, false}, {2, false}, {3, true}} {
		f := newCondFixture(t)
		card := f.graveyardCreature("{2}{G}")
		if f.me.Counters == nil {
			f.me.Counters = map[string]int{}
		}
		f.me.Counters[CounterExperience] = c.exp
		a := f.targetedAccess(t, []uuid.UUID{card}, ret)
		if !a.writes[card] || !a.cards[f.me.ID] || !a.experienceReads[f.me.ID] {
			t.Errorf("%d experience: writes %v, cards %v, experience reads %v", c.exp, a.writes, a.cards, a.experienceReads)
		}
		if got := a.emits[EventETB]; got != c.entered {
			t.Errorf("%d experience: emits ETB %v, want %v", c.exp, got, c.entered)
		}
		if !a.emits[EventZoneMove] {
			t.Errorf("%d experience: no zone move", c.exp)
		}
	}
}

func TestReturnByExperienceConflictsOnlyWithWhatCanMoveTheCounters(t *testing.T) {
	ret := FootprintStep{Kind: FootprintReturnTargetByExperience}
	for _, c := range []struct {
		name  string
		other FootprintStep
		ask   bool
	}{
		{"an experience counter", FootprintStep{Kind: FootprintPlayerCounter, N: 1, Counter: CounterExperience}, true},
		{"energy", FootprintStep{Kind: FootprintEnergy, N: 1}, true},
		{"a draw", FootprintStep{Kind: FootprintDraw, N: 1}, false},
		{"a life gain", FootprintStep{Kind: FootprintGainLife, N: 2}, false},
		{"a next-spell promise", FootprintStep{Kind: FootprintNextSpellPromise}, false},
	} {
		f := newCondFixture(t)
		card := f.graveyardCreature("{1}")
		a := f.targetedAccess(t, []uuid.UUID{card}, ret)
		b := f.mustAccess(t, c.other)
		if got := f.conflict(a, b) != ""; got != c.ask {
			t.Errorf("beside %s: asks %v (%q), want %v", c.name, got, f.conflict(a, b), c.ask)
		}
	}
}

func TestANextSpellPromiseTouchesNothing(t *testing.T) {
	f := newCondFixture(t)
	a := f.mustAccess(t, FootprintStep{Kind: FootprintNextSpellPromise})
	if len(a.emits) > 0 || len(a.writes) > 0 || len(a.cards) > 0 || len(a.life) > 0 || a.rules {
		t.Errorf("the promise touches something: %+v", a)
	}
	for _, other := range []FootprintStep{
		{Kind: FootprintNextSpellPromise},
		{Kind: FootprintDraw, N: 1},
		{Kind: FootprintCreateToken, N: 1},
	} {
		b, ok := f.access(t, other)
		if !ok {
			continue
		}
		if r := f.conflict(a, b); r != "" {
			t.Errorf("beside %s: asks %q", other.Kind, r)
		}
	}
}
