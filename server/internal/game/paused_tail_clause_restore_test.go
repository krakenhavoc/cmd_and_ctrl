package game

import (
	"testing"

	"github.com/google/uuid"
)

// paused_tail_clause_restore_test.go — a triggered item parked in the
// paused resolution tail (resolution_tail.go) whose row builds its
// target clause from the trigger context (TargetsFrom) gets the clause
// back on restore, as a stack item and a queued trigger do
// (rederiveTriggerClauseLocked). eng21's soak found a restore point at
// seed 21608003, turn 6, holding Diluvian Primordial's enters trigger
// in the tail while its first cast waited: the tail restored with no
// clause, and the next capture wrote it without one.

const tailClauseKey = "Tail Probe — -1/-1 counter on up to one creature they control"

func tailClauseRow() TriggeredAbility {
	row := trigDrainRow(tailClauseKey)
	row.AppliesTo = func(Event, *Card, Characteristic, *Game) bool { return true }
	row.TargetsFrom = func(tc TriggerContext, _ *Card, _ *Game) *TargetSpec {
		player := tc.Event.Actor
		return &TargetSpec{
			Mode: "creature", Label: "up to one target creature that player controls",
			Zones: []ZoneKind{ZoneBattlefield},
			CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool {
				return c.IsCreature() && c.Controller == player
			},
			Min: 0, Max: 1,
		}
	}
	return row
}

func TestAPausedTailTriggerKeepsItsContextBuiltClauseAcrossARestore(t *testing.T) {
	withTrigCatalog(t, tailClauseRow())
	g := newActiveGame(t)
	_, item := fireTrigProbe(t, g)
	if item.targetSpec == nil {
		t.Fatal("the harvest built no clause for the probe's trigger")
	}
	// The resolution is parked behind one of its own prompts: the tail
	// holds the item, as at the soak's restore point.
	g.WithWriteLock(func() {
		g.PendingTriggers = nil
		g.pausedResolutionTail = &resolutionTail{item: item}
	})
	snap := g.CaptureSnapshot()
	if !snap.Restorable() {
		t.Fatalf("a parked tail blocks the restore point: %+v", snap.Continuations)
	}
	if snap.PausedResolutionTail == nil || !snap.PausedResolutionTail.Item.HasTargetSpec {
		t.Fatal("the capture did not record the tail item's clause")
	}
	restored, err := throughJSON(t, snap).RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	restored.WithWriteLock(func() {
		tail := restored.pausedResolutionTail
		if tail == nil || tail.item == nil {
			t.Fatal("the restored game lost the paused tail")
		}
		if tail.item.targetSpec == nil {
			t.Fatal("the restored tail's trigger has no target clause")
		}
		if tail.item.targetSpec.Label != "up to one target creature that player controls" {
			t.Errorf("restored clause = %q, want the row's context-built one", tail.item.targetSpec.Label)
		}
	})
	if again := restored.CaptureSnapshot(); again.PausedResolutionTail == nil || !again.PausedResolutionTail.Item.HasTargetSpec {
		t.Error("a capture of the restored game dropped the tail item's clause")
	}
}
