package game

import (
	"testing"

	"github.com/google/uuid"
)

// token_counters_footprint_test.go — #8673: the batch-level guard of
// FootprintTransformSourceAtCounters. Each item alone stays below the
// threshold, so counterThresholdReachedLocked is what sees two of them
// reaching it together.
func TestCounterThresholdReachedCountsTheWholeBatch(t *testing.T) {
	g := NewGame()
	amulet := uuid.New()
	g.Battlefield.PushTop(Card{InstanceID: amulet, Name: "Amulet", TypeLine: "Artifact", Counters: map[string]int{CounterCharge: 2}})
	item := func(src uuid.UUID, charge int, threshold bool) triggerAccess {
		a := newTriggerAccess(uuid.Nil)
		a.source = src
		a.countersOn[amulet] = true
		a.sourceCounters = map[string]int{CounterCharge: charge}
		if threshold {
			a.counterThresholds = map[string]int{CounterCharge: 4}
		}
		return a
	}
	cases := []struct {
		name string
		accs []triggerAccess
		want bool
	}{
		{"one item, two counters to three", []triggerAccess{item(amulet, 1, true)}, false},
		{"two items, two counters to four", []triggerAccess{item(amulet, 1, true), item(amulet, 1, true)}, true},
		{"a counter from another source's item", []triggerAccess{item(amulet, 1, true), item(uuid.New(), 0, false)}, true},
	}
	for _, c := range cases {
		var got bool
		g.WithWriteLock(func() { _, got = g.counterThresholdReachedLocked(c.accs) })
		if got != c.want {
			t.Errorf("%s: reached %v, want %v", c.name, got, c.want)
		}
	}
}
