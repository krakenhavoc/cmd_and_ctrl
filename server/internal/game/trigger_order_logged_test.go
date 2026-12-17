package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_order_logged_test.go — #6697: a batch the game orders itself
// (identical or independent triggers, or a seat in "never" mode) says so
// with one EventTriggersOrdered per seat, which the public log prints.

func triggersOrderedEvents(g *Game) []Event {
	var out []Event
	g.WithWriteLock(func() {
		for _, e := range g.Events {
			if e.Kind == EventTriggersOrdered {
				out = append(out, e)
			}
		}
	})
	return out
}

func TestABatchTheGameOrdersIsLogged(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	queueProwessForTest(g, me)
	queueProwessForTest(g, me)
	if !drainForTest(g) {
		t.Fatal("held behind a prompt")
	}
	evs := triggersOrderedEvents(g)
	if len(evs) != 1 {
		t.Fatalf("%d triggers_ordered events, want 1", len(evs))
	}
	if evs[0].Actor != me.ID || evs[0].Amount != 2 || evs[0].Call != TriggersOrderedIndependent {
		t.Errorf("event %+v, want actor %v, amount 2, call %q", evs[0], me.ID, TriggersOrderedIndependent)
	}
}

// A never seat's batch whose order can't change the game is logged as
// the seat's choice. (One whose order can is answered with the
// suggested order instead, #6721.)
func TestANeverSeatsBatchIsLoggedAsItsChoice(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if err := g.SetTriggerOrderPreference(me.ID, TriggerOrderNever); err != nil {
		t.Fatal(err)
	}
	queueProwessForTest(g, me)
	queueProwessForTest(g, me)
	if !drainForTest(g) {
		t.Fatal("held behind a prompt")
	}
	evs := triggersOrderedEvents(g)
	if len(evs) != 1 || evs[0].Call != TriggersOrderedNever || evs[0].Amount != 2 {
		t.Fatalf("events %+v, want one %q of 2", evs, TriggersOrderedNever)
	}
}

// A batch the player ordered, and a lone trigger, are not logged.
func TestAnAnsweredBatchAndALoneTriggerAreNotLogged(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var log []string
	a, b := queueTwoDifferentForTest(g, me, &log)
	if drainForTest(g) {
		t.Fatal("two different triggers drained without a prompt")
	}
	prompt := findTriggerOrderPrompt(g, me.ID)
	if prompt == nil {
		t.Fatal("no prompt")
	}
	if err := g.ResolveTriggerOrder(prompt.ID, me.ID, []uuid.UUID{a.ID, b.ID}); err != nil {
		t.Fatal(err)
	}
	queueTriggerForTest(g, me, uuid.New(), "C", &log)
	drainForTest(g)
	if evs := triggersOrderedEvents(g); len(evs) != 0 {
		t.Errorf("logged %+v", evs)
	}
}
