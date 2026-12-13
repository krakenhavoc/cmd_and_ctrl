package db

import (
	"context"
	"testing"
)

// Tests for migration 0048 (a person's friend link, ADR 0213 slice 7):
// one row per person, one person per hash, and the hand rollback in
// docs/environments.md.

const friendCodesVersion = 48

func TestMigration0048OneLinkPerPersonAndPerHash(t *testing.T) {
	d := openAtVersion(t, friendCodesVersion-1)
	if err := migrate(context.Background(), d); err != nil {
		t.Fatalf("migrate to latest: %v", err)
	}
	mustExec(t, d, `INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES ('u1', 'Ana', 1, 1), ('u2', 'Bo', 1, 1)`)
	mustExec(t, d, `INSERT INTO friend_codes (user_id, code_hash, created_at) VALUES ('u1', 'h1', 1)`)
	if _, err := d.Exec(`INSERT INTO friend_codes (user_id, code_hash, created_at) VALUES ('u1', 'h2', 2)`); err == nil {
		t.Error("a second link for one person was accepted")
	}
	if _, err := d.Exec(`INSERT INTO friend_codes (user_id, code_hash, created_at) VALUES ('u2', 'h1', 2)`); err == nil {
		t.Error("one hash for two people was accepted")
	}
	if _, err := d.Exec(`INSERT INTO friend_codes (user_id, code_hash, created_at) VALUES ('nobody', 'h3', 2)`); err == nil {
		t.Error("a link for no account was accepted")
	}
}

func TestMigration0048RollbackByHand(t *testing.T) {
	ctx := context.Background()
	d := openAtVersion(t, friendCodesVersion)
	mustExec(t, d, `INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES ('u1', 'Ana', 1, 1)`)
	mustExec(t, d, `INSERT INTO friend_codes (user_id, code_hash, created_at) VALUES ('u1', 'h1', 1)`)
	mustExec(t, d, `DROP TABLE friend_codes`)
	mustExec(t, d, `DELETE FROM schema_migrations WHERE version = ?`, friendCodesVersion)
	if v, _ := currentSchemaVersion(ctx, d); v >= friendCodesVersion {
		t.Fatalf("after the rollback the version is %d, want below %d", v, friendCodesVersion)
	}
	if err := migrate(ctx, d); err != nil {
		t.Fatalf("roll forward again: %v", err)
	}
	var n int
	if err := d.QueryRow(`SELECT COUNT(*) FROM friend_codes`).Scan(&n); err != nil || n != 0 {
		t.Errorf("after the round trip: %d rows, %v", n, err)
	}
}
