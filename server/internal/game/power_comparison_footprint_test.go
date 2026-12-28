package game

import (
	"testing"

	"github.com/google/uuid"
)

// power_comparison_footprint_test.go — #8754: a
// FootprintCondSubjectOutpowersSource item ties with another only where
// the other can change the comparison. An item that adds the same +1/+1
// counters to both creatures doesn't; one that touches one of them alone,
// or does anything else, does.
func TestPowerComparisonCommutesOnlyWithTheSameOnBoth(t *testing.T) {
	g := NewGame()
	subject, source := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{subject, source} {
		g.Battlefield.PushTop(Card{InstanceID: id, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	}
	pelt := newTriggerAccess(uuid.New())
	pelt.steps = []FootprintStep{{Kind: FootprintCondition, Cond: FootprintCondSubjectOutpowersSource}, {Kind: FootprintCounterOnSource, N: 1, Counter: CounterPlusOne}}
	pelt.reads[subject], pelt.reads[source], pelt.writes[source] = true, true, true
	pelt.powerCompared = [2]uuid.UUID{subject, source}

	crusade := func(ids ...uuid.UUID) *triggerAccess {
		a := newTriggerAccess(uuid.New())
		a.steps = []FootprintStep{{Kind: FootprintCounterOnEachCreature, N: 1, Counter: CounterPlusOne}}
		for _, id := range ids {
			a.reads[id], a.writes[id] = true, true
		}
		a.emit(EventCounterPlaced)
		return &a
	}
	both := crusade(subject, source)
	if g.powerComparisonSeesLocked(both, &pelt) {
		t.Error("a counter on each of the two changes the comparison")
	}
	for _, id := range []uuid.UUID{subject, source} {
		if !g.comparisonCommutesOnLocked(both, &pelt, id) || !g.comparisonCommutesOnLocked(&pelt, both, id) {
			t.Errorf("a counter on each of the two: a tie on %v", id)
		}
	}
	for name, a := range map[string]*triggerAccess{
		"a counter on the subject alone": crusade(subject),
		"a counter on the source alone":  crusade(source),
		"a counter on each and a draw": func() *triggerAccess {
			a := crusade(subject, source)
			a.steps = append(a.steps, FootprintStep{Kind: FootprintDraw, N: 1})
			return a
		}(),
		"a counter on attackers": func() *triggerAccess {
			a := crusade(subject, source)
			a.steps[0].Attacking = true
			return a
		}(),
		"a token entering": func() *triggerAccess {
			a := newTriggerAccess(uuid.New())
			a.steps = []FootprintStep{{Kind: FootprintCreateToken, N: 1}}
			a.emit(EventETB, EventTokenCreated)
			return &a
		}(),
	} {
		if !g.powerComparisonSeesLocked(a, &pelt) {
			t.Errorf("%s: the comparison is read as unchanged", name)
		}
		if g.comparisonCommutesOnLocked(a, &pelt, source) {
			t.Errorf("%s: no tie on the source", name)
		}
	}
	// An item that touches neither and enters nothing reads as apart.
	other := newTriggerAccess(uuid.New())
	other.steps = []FootprintStep{{Kind: FootprintGainLife, N: 1}}
	other.life[uuid.New()] = lifeUp
	if g.powerComparisonSeesLocked(&other, &pelt) {
		t.Error("a life gain changes the comparison")
	}
	// The subject gone from the battlefield: the counter reaches the source
	// alone.
	g.Battlefield.Cards = g.Battlefield.Cards[1:]
	if !g.powerComparisonSeesLocked(both, &pelt) {
		t.Error("with one of the two gone, a counter on each is read as the same on both")
	}
}
