package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// #10158: a delayed trigger's objects (DelayedTrigger.Cards) ride its
// stack item as TargetCard refs, but they are not targets. When every
// one of them is gone (a myriad token that died in combat, "sacrifice
// it at end of turn" on a token already sacrificed), the ability still
// resolves and doesn't affect them (CR 603.7c). It is not "countered by
// game rules": CR 608.2b's re-check is for a spell or ability that
// specifies targets.

// scheduleObjectsProbe queues an end-step delayed trigger naming
// cards, whose body counts its resolutions.
func scheduleObjectsProbe(g *Game, controller uuid.UUID, cards []uuid.UUID, fired *int) {
	g.WithWriteLock(func() {
		g.ScheduleDelayedTriggerForEffect(DelayedTrigger{
			Controller: controller,
			Label:      "probe — exile the tokens",
			At:         StepEnd,
			Cards:      cards,
			Body: testBody(func(_ *Game, _ *StackItem) error {
				*fired++
				return nil
			}),
		})
	})
}

func TestDelayedTriggerWithItsObjectsGoneResolvesWithoutFizzling(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	token := pushToken(g, me, "Dispatcher Copy", "Creature — Squirrel")
	fired := 0
	scheduleObjectsProbe(g, me.ID, []uuid.UUID{token}, &fired)

	// The token ceases to exist before the trigger resolves (CR 111.7).
	g.WithWriteLock(func() {
		if _, err := g.Battlefield.Remove(token); err != nil {
			t.Fatalf("remove token: %v", err)
		}
	})
	fizzles := countEventsOfKind(g, EventFizzle)
	resolves := countEventsOfKind(g, EventResolve)

	advanceTo(t, g, StepEnd)
	settleStack(t, g)
	if got := countEventsOfKind(g, EventFizzle) - fizzles; got != 0 {
		t.Errorf("delayed trigger with its object gone logged %d fizzles, want 0 (CR 603.7c, not 608.2b)", got)
	}
	if got := countEventsOfKind(g, EventResolve) - resolves; got < 1 {
		t.Errorf("delayed trigger logged %d resolutions, want it to resolve", got)
	}
	if fired != 1 {
		t.Errorf("body ran %d times, want 1 (it resolves and finds nothing to affect)", fired)
	}
}

// The mark rides a snapshot and a clone, so a restored table answers
// the same way.
func TestDelayedTriggerObjectsMarkSurvivesARestore(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	token := pushToken(g, me, "Dispatcher Copy", "Creature — Squirrel")
	fired := 0
	scheduleObjectsProbe(g, me.ID, []uuid.UUID{token}, &fired)
	advanceTo(t, g, StepEnd)

	var item *StackItem
	for _, it := range g.StackMeta {
		item = it
	}
	if item == nil {
		for _, pt := range g.PendingTriggers {
			item = pt
		}
	}
	if item == nil || !item.TargetsAreObjects {
		t.Fatalf("fired delayed trigger item %+v, want TargetsAreObjects", item)
	}

	settled := func(g *Game) {
		t.Helper()
		g.WithWriteLock(func() { _, _ = g.Battlefield.Remove(token) })
		before := countEventsOfKind(g, EventFizzle)
		settleStack(t, g)
		if got := countEventsOfKind(g, EventFizzle) - before; got != 0 {
			t.Errorf("restored item fizzled %d times, want 0", got)
		}
	}

	snap := g.CaptureSnapshot()
	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	var back GameSnapshot
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	restored, err := back.RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	settled(restored)
	settled(g.Clone())
}

// A delayed trigger that really targets still fizzles when its target is
// gone (CR 608.2b).
func TestTargetedDelayedTriggerStillFizzlesWithItsTargetGone(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	bear := pushCreatureFor(t, g, g.Seats[1], 2, 2)
	var saw []uuid.UUID
	targetedProbe(g, me, &saw)

	emitCast(g, me, uuid.New())
	prompt := pickTargetPrompt(g)
	if prompt == nil {
		t.Fatal("no pick_target prompt when the trigger fired")
	}
	if err := g.ResolvePickTarget(prompt.ID, me, TargetRef{Kind: TargetCard, ID: bear}); err != nil {
		t.Fatalf("ResolvePickTarget: %v", err)
	}
	for _, it := range g.StackMeta {
		if it.TargetsAreObjects {
			t.Fatal("a targeted delayed trigger's item is marked as carrying objects")
		}
	}
	g.WithWriteLock(func() {
		if _, err := g.Battlefield.Remove(bear); err != nil {
			t.Fatalf("remove bear: %v", err)
		}
	})
	before := countEventsOfKind(g, EventFizzle)
	settleStack(t, g)
	if got := countEventsOfKind(g, EventFizzle) - before; got != 1 {
		t.Errorf("targeted delayed trigger fizzled %d times, want 1", got)
	}
	if len(saw) != 0 {
		t.Errorf("the body ran with its only target gone: %v", saw)
	}
}
