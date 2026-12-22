package game

import (
	"testing"
)

// trial_log_test.go pins cloneForTrialLocked (#7282, #3615 perf8): a
// throwaway trial clone writes its events into the original's spare
// log capacity instead of copying the whole log, and nothing that
// reads the original, or a snapshot of it, can tell.

func TestTrialCloneBorrowsTheSpareLogAndLeavesTheOriginalAlone(t *testing.T) {
	g := newActiveGame(t)
	emitFillerEvents(g, 1000)
	// Make sure there is spare capacity to lend.
	g.WithWriteLock(func() {
		g.Events = append(make([]Event, 0, len(g.Events)+512), g.Events...)
	})
	snap := g.Clone()
	n := len(g.Events)
	lastSeq := g.Events[n-1].Seq
	g.WithWriteLock(func() {
		trial, lent := g.cloneForTrialLocked()
		if !lent {
			t.Fatal("a game with spare log capacity did not lend it")
		}
		// A second trial at the same time copies, as before.
		other, lent2 := g.cloneForTrialLocked()
		if lent2 {
			t.Fatal("two trials borrowed the same spare capacity at once")
		}
		for i := 0; i < 3; i++ {
			trial.EmitEvent(Event{Kind: EventTapCard, Actor: g.Seats[0].ID})
			other.EmitEvent(Event{Kind: EventUntapCard, Actor: g.Seats[0].ID})
		}
		if &trial.Events[0] != &g.Events[0] {
			t.Error("the lending trial copied the log")
		}
		if &other.Events[0] == &g.Events[0] {
			t.Error("the second trial writes into the original's array")
		}
		if len(trial.Events) != n+3 || trial.Events[n].Seq != lastSeq+1 {
			t.Errorf("trial log: len %d, first new seq %d", len(trial.Events), trial.Events[n].Seq)
		}
		if other.Events[n].Kind != EventUntapCard {
			t.Errorf("second trial's first event is %s", other.Events[n].Kind)
		}
		g.returnTrialLog(lent2)
		g.returnTrialLog(lent)
		if len(g.Events) != n || g.Events[n-1].Seq != lastSeq {
			t.Fatalf("the original's log changed: len %d", len(g.Events))
		}
		// Returned: the next trial may borrow again.
		again, lent3 := g.cloneForTrialLocked()
		if !lent3 {
			t.Error("the loan was not returned")
		}
		_ = again
		g.returnTrialLog(lent3)
	})
	// The original's next event overwrites the trial's slot.
	emitFillerEvents(g, 1)
	if got := g.Events[n]; got.Kind != EventDrawCard || got.Seq != lastSeq+1 {
		t.Errorf("the original's next event reads %s seq %d", got.Kind, got.Seq)
	}
	if len(snap.Events) != n || snap.Events[n-1].Seq != lastSeq {
		t.Errorf("a snapshot taken before the trial changed: len %d", len(snap.Events))
	}
}

// A log with no spare capacity (a clone's, a restored one) lends
// nothing: the trial copies on its first event, as every clone did.
func TestTrialCloneOfACappedLogCopies(t *testing.T) {
	g := newActiveGame(t)
	emitFillerEvents(g, 10)
	c := g.Clone()
	c.WithWriteLock(func() {
		trial, lent := c.cloneForTrialLocked()
		defer c.returnTrialLog(lent)
		if lent {
			t.Fatal("a capped log was lent")
		}
		trial.EmitEvent(Event{Kind: EventTapCard, Actor: c.Seats[0].ID})
		if &trial.Events[0] == &c.Events[0] {
			t.Error("the trial wrote into a capped log's array")
		}
	})
}
