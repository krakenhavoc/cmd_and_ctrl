package game

import (
	"reflect"
	"testing"
)

// mulligan_window_plan_restore_test.go — a restore point taken while
// the opening mulligan window is open restores as it was captured. The
// first turn's plan is not built until the window closes, so the
// capture holds no turnPlan and no nextPhaseId; restoreGame read that
// as a file from before the plan existed (ADR 0059) and built the
// template's tail, so the next capture differed from the file. eng21's
// soak found it at seed 21600000's first restore point.

func TestAMulliganWindowRestorePointRestoresWithoutAPlan(t *testing.T) {
	g := startMulliganTable(t, 4, 0)
	snap := g.CaptureSnapshot()
	if len(snap.TurnPlan) != 0 || snap.NextPhaseID != 0 {
		t.Fatalf("the open window already has a plan (%d steps, next phase %d): the test no longer reaches the case", len(snap.TurnPlan), snap.NextPhaseID)
	}
	if !snap.Restorable() {
		t.Fatalf("the mulligan window blocks the restore point: %+v", snap.Continuations)
	}
	restored, err := throughJSON(t, snap).RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	again := restored.CaptureSnapshot()
	if len(again.TurnPlan) != 0 || again.NextPhaseID != 0 {
		t.Errorf("the restored window has a plan the live one lacks: %d steps, next phase %d", len(again.TurnPlan), again.NextPhaseID)
	}
	if again.Turn != snap.Turn {
		t.Errorf("restored turn cursor = %+v, want %+v", again.Turn, snap.Turn)
	}

	// Both tables keep and go on to the first turn the same way.
	for _, gm := range []*Game{g, restored} {
		for seat := range 4 {
			keep(t, gm, seat)
		}
	}
	live, back := g.CaptureSnapshot(), restored.CaptureSnapshot()
	if live.Turn != back.Turn || live.NextPhaseID != back.NextPhaseID || !reflect.DeepEqual(live.TurnPlan, back.TurnPlan) {
		t.Errorf("after the keeps the restored table's turn differs:\n live %+v next %d plan %v\n back %+v next %d plan %v",
			live.Turn, live.NextPhaseID, live.TurnPlan, back.Turn, back.NextPhaseID, back.TurnPlan)
	}
}
