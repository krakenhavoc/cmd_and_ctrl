package game

import (
	"testing"

	"github.com/google/uuid"
)

// resolving_trigger_clause_test.go — a triggered item in the resolving
// slot whose row builds its target clause from the trigger context
// (TargetsFrom) gets the clause back on restore, as a stack item and a
// queued trigger do (rederiveTriggerClauseLocked). eng20's soak found a
// restore point holding Persistent Constrictor's upkeep trigger in the
// slot: it restored with no clause, and the next capture wrote it
// without one.

const trigClauseKey = "Trig Probe — -1/-1 counter on up to one creature they control"

// trigClauseRow is a declared upkeep trigger whose clause reads the
// trigger context: "up to one target creature that player controls".
func trigClauseRow() TriggeredAbility {
	row := trigDrainRow(trigClauseKey)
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

func TestAResolvingTriggerKeepsItsContextBuiltClauseAcrossARestore(t *testing.T) {
	withTrigCatalog(t, trigClauseRow())
	g := newActiveGame(t)
	_, item := fireTrigProbe(t, g)
	if item.targetSpec == nil {
		t.Fatal("the harvest built no clause for the probe's trigger")
	}
	// The trigger has resolved and the slot still holds it until the
	// next event batch, as at the soak's restore point.
	g.WithWriteLock(func() {
		g.PendingTriggers = nil
		g.resolving = &resolvingItem{item: item, sourceEpoch: -1}
	})
	snap := g.CaptureSnapshot()
	if !snap.Restorable() {
		t.Fatalf("a spent resolving trigger blocks the restore point: %+v", snap.Continuations)
	}
	if snap.Resolving == nil || !snap.Resolving.Item.HasTargetSpec {
		t.Fatal("the capture did not record the resolving item's clause")
	}
	restored, err := throughJSON(t, snap).RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	restored.WithWriteLock(func() {
		got, ok := restored.stackAbilityLocked(item.ID)
		if !ok {
			t.Fatal("the restored slot lost the resolving trigger")
		}
		if got.targetSpec == nil {
			t.Fatal("the restored resolving trigger has no target clause")
		}
		if got.targetSpec.Label != "up to one target creature that player controls" {
			t.Errorf("restored clause = %q, want the row's context-built one", got.targetSpec.Label)
		}
	})
	// And the next capture still writes it, so a second restart keeps it.
	if again := restored.CaptureSnapshot(); again.Resolving == nil || !again.Resolving.Item.HasTargetSpec {
		t.Error("a capture of the restored game dropped the resolving item's clause")
	}
}
