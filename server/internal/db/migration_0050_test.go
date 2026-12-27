package db

import (
	"context"
	"database/sql"
	"testing"
)

// Tests for migration 0050 (a scheduled table remembers its last move,
// ADR 0215's amendment of 2026-12-27): a plan already there has no move,
// and the hand rollback in docs/environments.md.

const scheduledMovedVersion = 50

const insertPlanBefore0050 = `INSERT INTO scheduled_tables
	(id, host_user_id, name, starts_at, length_minutes, zone, players, status, moves, created_at, updated_at)
	VALUES ('p1', 'u1', 'FNM', 10, 180, 'UTC', 4, 'scheduled', 1, 1, 1)`

func TestMigration0050LeavesExistingPlansUnmoved(t *testing.T) {
	d := openAtVersion(t, scheduledMovedVersion-1)
	mustExec(t, d, `INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES ('u1', 'Ana', 1, 1)`)
	mustExec(t, d, insertPlanBefore0050)
	if err := migrate(context.Background(), d); err != nil {
		t.Fatalf("migrate to latest: %v", err)
	}
	var at, from sql.NullInt64
	if err := d.QueryRow(`SELECT moved_at, moved_from FROM scheduled_tables WHERE id = 'p1'`).Scan(&at, &from); err != nil {
		t.Fatal(err)
	}
	if at.Valid || from.Valid {
		t.Errorf("a plan from before the migration: moved_at %v, moved_from %v, want NULL", at, from)
	}
}

func TestMigration0050RollbackByHand(t *testing.T) {
	ctx := context.Background()
	d := openAtVersion(t, scheduledMovedVersion)
	mustExec(t, d, `INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES ('u1', 'Ana', 1, 1)`)
	mustExec(t, d, insertPlanBefore0050)
	mustExec(t, d, `ALTER TABLE scheduled_tables DROP COLUMN moved_at`)
	mustExec(t, d, `ALTER TABLE scheduled_tables DROP COLUMN moved_from`)
	mustExec(t, d, `DELETE FROM schema_migrations WHERE version = ?`, scheduledMovedVersion)
	if v, _ := currentSchemaVersion(ctx, d); v >= scheduledMovedVersion {
		t.Fatalf("after the rollback the version is %d, want below %d", v, scheduledMovedVersion)
	}
	if err := migrate(ctx, d); err != nil {
		t.Fatalf("roll forward again: %v", err)
	}
	var n int
	if err := d.QueryRow(`SELECT COUNT(*) FROM scheduled_tables WHERE moved_at IS NULL`).Scan(&n); err != nil || n != 1 {
		t.Errorf("after the round trip: %d plans, %v", n, err)
	}
}
