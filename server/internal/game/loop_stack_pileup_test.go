package game

import (
	"testing"

	"github.com/google/uuid"
)

// loop_stack_pileup_test.go — #10142: the cycle detector counts the
// stack's objects instead of fingerprinting the stack, so a mandatory
// loop that leaves the same ability under itself each time round
// (Hangarback Walker's Thopter trigger under Luminous Broodmoth's
// return, in the arena) is still one loop, and a batch of one trigger
// draining (CR 603.2c) is still none.

const (
	pile10142Oracle = "test-10142-batch"
	pile10142Label  = "Batch Engine — nothing happens"
)

// TestADrainingBatchOfOneTriggerIsNoLoop: twelve copies of the same
// trigger resolve one after another with nothing else changing. The
// stack shrinks each time, so the batch ends by itself and the detector
// must not announce it.
func TestADrainingBatchOfOneTriggerIsNoLoop(t *testing.T) {
	g := newActiveGame(t)
	p := g.Seats[0]
	for i := 0; i < 12; i++ {
		g.Battlefield.PushTop(Card{InstanceID: uuid.New(), Name: "Batch Engine", OracleID: pile10142Oracle, TypeLine: "Enchantment", Owner: p.ID, Controller: p.ID})
	}
	withCatalogTriggers(t, func(id string) []TriggeredAbility {
		if id != pile10142Oracle {
			return nil
		}
		return []TriggeredAbility{drawLifeTrigger(pile10142Label, drawYouGain, func(*Game, uuid.UUID, uuid.UUID) error { return nil })}
	})
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(uuid.Nil, p.ID, 1); err != nil {
			t.Fatalf("gain: %v", err)
		}
		g.runStateChecksLocked()
	})
	for i := 0; i < 200 && g.State == StateActive && (len(g.StackMeta) > 0 || len(g.PendingTriggers) > 0); i++ {
		answered := false
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == PendingChoiceTriggerOrder {
				if err := g.ResolveTriggerOrder(c.ID, c.Chooser, append([]uuid.UUID(nil), c.TriggerOrderIDs...)); err != nil {
					t.Fatalf("ResolveTriggerOrder: %v", err)
				}
				answered = true
				break
			}
		}
		if !answered {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("pass %d: %v", i, err)
			}
		}
		if g.LoopCycle != nil {
			t.Fatalf("a draining batch was announced as a loop: %+v", g.LoopCycle)
		}
	}
	if len(g.StackMeta) > 0 || g.State != StateActive {
		t.Fatalf("the batch didn't drain: stack %d, state %v", len(g.StackMeta), g.State)
	}
}

// TestAnAbilityPilingUpUnderTheLoopIsNoProgress: the ping-pong with one
// more of the same trigger left under the loop each time round is still
// CR 104.4b's mandatory loop with no way to stop. The pile is not a net
// change the table is shown.
func TestAnAbilityPilingUpUnderTheLoopIsNoProgress(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	pile := TriggeredAbility{
		Watches: []EventKind{EventChangeLife},
		AppliesTo: func(ev Event, source *Card, _ Characteristic, _ *Game) bool {
			return ev.Target == source.Controller && ev.Amount > 0
		},
		Build: func(_ Event, source *Card, _ Characteristic, _ *Game) *StackItem {
			return newTriggeredItemForTest(source, pile10142Label, func(*Game, *StackItem) error { return nil })
		},
	}
	g.Battlefield.PushTop(Card{InstanceID: uuid.New(), Name: "Batch Engine", OracleID: pile10142Oracle, TypeLine: "Enchantment", Owner: me.ID, Controller: me.ID})
	ebb := drawLifeTrigger(drawLabelEbb, drawYouGain, drawLoseOne)
	flow := drawLifeTrigger(drawLabelFlow, drawYouLose, drawGainOne)
	ebbID, flowID := uuid.New(), uuid.New()
	for _, c := range []Card{
		{InstanceID: ebbID, Name: "Ebb Engine", OracleID: drawOracleEbb, TypeLine: "Enchantment", Owner: me.ID, Controller: me.ID},
		{InstanceID: flowID, Name: "Flow Engine", OracleID: drawOracleFlow, TypeLine: "Enchantment", Owner: me.ID, Controller: me.ID},
	} {
		g.Battlefield.PushTop(c)
	}
	withCatalogTriggers(t, func(id string) []TriggeredAbility {
		switch id {
		case drawOracleEbb:
			return []TriggeredAbility{ebb}
		case drawOracleFlow:
			return []TriggeredAbility{flow}
		case pile10142Oracle:
			return []TriggeredAbility{pile}
		}
		return nil
	})
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 1); err != nil {
			t.Fatalf("seed the loop: %v", err)
		}
		g.runStateChecksLocked()
	})
	orders := 0
	for i := 0; i < 400 && g.State == StateActive; i++ {
		answered := false
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == PendingChoiceTriggerOrder {
				// Ebb's trigger on top, the pile's under it.
				order := append([]uuid.UUID(nil), c.TriggerOrderIDs...)
				for j, id := range order {
					if it := g.pendingTriggerByIDForTest(id); it != nil && it.Label == drawLabelEbb && j != 0 {
						order[0], order[j] = order[j], order[0]
					}
				}
				if err := g.ResolveTriggerOrder(c.ID, c.Chooser, order); err != nil {
					t.Fatalf("ResolveTriggerOrder: %v", err)
				}
				answered, orders = true, orders+1
				break
			}
		}
		if !answered {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("pass %d: %v", i, err)
			}
		}
	}
	if orders < 3 {
		t.Fatalf("answered %d trigger orders, want one each time round", orders)
	}
	o := g.Result()
	if o == nil || o.Kind != OutcomeDraw || o.Cause != OutcomeCauseMandatoryLoop {
		t.Fatalf("outcome %+v (stack %d), want a mandatory-loop draw", o, len(g.StackMeta))
	}
}

func (g *Game) pendingTriggerByIDForTest(id uuid.UUID) *StackItem {
	for _, it := range g.PendingTriggers {
		if it != nil && it.ID == id {
			return it
		}
	}
	return nil
}
