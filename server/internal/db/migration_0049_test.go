package db

import (
	"context"
	"testing"
)

// Tests for migration 0049 (seats saved for friends on a scheduled
// table, ADR 0215 slice 9): one row per plan and person, gone with the
// plan, and the hand rollback in docs/environments.md.

const scheduledSavedVersion = 49

func TestMigration0049OneSavedSeatPerPersonAndGoneWithThePlan(t *testing.T) {
	d := openAtVersion(t, scheduledSavedVersion-1)
	if err := migrate(context.Background(), d); err != nil {
		t.Fatalf("migrate to latest: %v", err)
	}
	mustExec(t, d, `INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES ('u1', 'Ana', 1, 1), ('u2', 'Bo', 1, 1)`)
	mustExec(t, d, `INSERT INTO scheduled_tables (id, host_user_id, name, starts_at, length_minutes, zone, players, status, created_at, updated_at)
		VALUES ('p1', 'u1', 'FNM', 10, 180, 'UTC', 4, 'scheduled', 1, 1)`)
	mustExec(t, d, `INSERT INTO scheduled_saved (schedule_id, user_id, created_at) VALUES ('p1', 'u2', 1)`)
	if _, err := d.Exec(`INSERT INTO scheduled_saved (schedule_id, user_id, created_at) VALUES ('p1', 'u2', 2)`); err == nil {
		t.Error("a second saved seat for one person on one plan was accepted")
	}
	if _, err := d.Exec(`INSERT INTO scheduled_saved (schedule_id, user_id, created_at) VALUES ('p1', 'nobody', 2)`); err == nil {
		t.Error("a saved seat for no account was accepted")
	}
	mustExec(t, d, `DELETE FROM scheduled_tables WHERE id = 'p1'`)
	var n int
	if err := d.QueryRow(`SELECT COUNT(*) FROM scheduled_saved`).Scan(&n); err != nil || n != 0 {
		t.Errorf("after the plan went: %d saved seats, %v", n, err)
	}
}

func TestMigration0049RollbackByHand(t *testing.T) {
	ctx := context.Background()
	d := openAtVersion(t, scheduledSavedVersion)
	mustExec(t, d, `DROP TABLE scheduled_saved`)
	mustExec(t, d, `DELETE FROM schema_migrations WHERE version = ?`, scheduledSavedVersion)
	if v, _ := currentSchemaVersion(ctx, d); v >= scheduledSavedVersion {
		t.Fatalf("after the rollback the version is %d, want below %d", v, scheduledSavedVersion)
	}
	if err := migrate(ctx, d); err != nil {
		t.Fatalf("roll forward again: %v", err)
	}
	var n int
	if err := d.QueryRow(`SELECT COUNT(*) FROM scheduled_saved`).Scan(&n); err != nil || n != 0 {
		t.Errorf("after the round trip: %d rows, %v", n, err)
	}
}
