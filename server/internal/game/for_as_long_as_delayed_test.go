package game

import (
	"testing"

	"github.com/google/uuid"
)

// S82 #5458 (Giant Oyster): a step delayed trigger whose stated duration is
// a "for as long as" (CR 611.2b) triggers at every matching step while the
// duration holds (CR 603.7b), and is gone for good once it ends: an
// untapped source does not fire it, and tapping the source again does not
// revive it.
func TestForAsLongAsDelayedTriggerEndsWithItsDuration(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	src := Card{InstanceID: uuid.New(), Name: "Source", TypeLine: "Creature — Oyster", Owner: me.ID, Controller: me.ID, Tapped: true}
	g.Battlefield.PushTop(src)
	fired := 0
	g.WithWriteLock(func() {
		g.recomputeLayersLocked()
		d, ok := g.ForAsLongAsSourceTappedDuration(src.InstanceID)
		if !ok {
			t.Fatal("no duration for a tapped source")
		}
		g.ScheduleDelayedTriggerForEffect(DelayedTrigger{
			Controller:   me.ID,
			SourceCardID: src.InstanceID,
			Label:        "probe — at each of your draw steps for as long as it remains tapped",
			At:           StepDraw,
			Duration:     &d,
			Body: testBody(func(_ *Game, _ *StackItem) error {
				fired++
				return nil
			}),
		})
		g.fireDelayedTriggersLocked(StepDraw)
	})
	settleStack(t, g)
	if fired < 1 || len(g.DelayedTriggers) != 1 {
		t.Fatalf("while tapped: fired %d, queued %d; want it fired and still queued (CR 603.7b)", fired, len(g.DelayedTriggers))
	}
	before := fired

	g.WithWriteLock(func() {
		if err := g.UntapTargetForEffect(src.InstanceID); err != nil {
			t.Fatalf("untap: %v", err)
		}
		g.recomputeLayersLocked()
	})
	if len(g.DelayedTriggers) != 0 {
		t.Fatalf("%d delayed triggers queued after the source untapped, want 0 (CR 611.2b)", len(g.DelayedTriggers))
	}
	g.WithWriteLock(func() {
		g.Battlefield.Cards[len(g.Battlefield.Cards)-1].Tapped = true
		g.fireDelayedTriggersLocked(StepDraw)
	})
	settleStack(t, g)
	if fired != before {
		t.Errorf("a re-tapped source revived the trigger: fired %d, was %d", fired, before)
	}
}

// The firing check alone: a trigger whose "for as long as" ended before
// any recompute swept it does not fire at its step.
func TestForAsLongAsDelayedTriggerDoesNotFireOnceEnded(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	src := Card{InstanceID: uuid.New(), Name: "Source", TypeLine: "Creature — Oyster", Owner: me.ID, Controller: me.ID, Tapped: true}
	g.Battlefield.PushTop(src)
	fired := 0
	g.WithWriteLock(func() {
		d, ok := g.ForAsLongAsSourceTappedDuration(src.InstanceID)
		if !ok {
			t.Fatal("no duration for a tapped source")
		}
		g.ScheduleDelayedTriggerForEffect(DelayedTrigger{
			Controller: me.ID, SourceCardID: src.InstanceID, Label: "probe", At: StepDraw, Duration: &d,
			Body: testBody(func(_ *Game, _ *StackItem) error { fired++; return nil }),
		})
		g.Battlefield.Cards[len(g.Battlefield.Cards)-1].Tapped = false
		g.fireDelayedTriggersLocked(StepDraw)
	})
	settleStack(t, g)
	if fired != 0 || len(g.DelayedTriggers) != 0 {
		t.Errorf("fired %d, queued %d; want 0 and dropped", fired, len(g.DelayedTriggers))
	}
}
