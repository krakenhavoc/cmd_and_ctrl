package db

import (
	"context"
	"testing"
)

// Tests for migration 0047 (the Discord status switch, ADR 0213 slice
// 6): one defaulted on-or-off column, and the hand rollback in
// docs/environments.md.

const discordStatusVersion = 47

func TestMigration0047DefaultsOffOnExistingRows(t *testing.T) {
	d := openAtVersion(t, discordStatusVersion-1)
	mustExec(t, d, `INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES ('u1', 'Ana', 1, 1)`)
	mustExec(t, d, `INSERT INTO social_prefs (user_id, presence, requests, updated_at) VALUES ('u1', 'nobody', 'nobody', 1)`)
	if err := migrate(context.Background(), d); err != nil {
		t.Fatalf("migrate to latest: %v", err)
	}
	var on int
	var presence string
	if err := d.QueryRow(`SELECT discord_status, presence FROM social_prefs WHERE user_id = 'u1'`).Scan(&on, &presence); err != nil {
		t.Fatal(err)
	}
	if on != 0 || presence != "nobody" {
		t.Errorf("u1 after the migration: discord_status %d presence %q, want 0 nobody", on, presence)
	}
	for _, bad := range []any{2, -1, "yes", nil} {
		if _, err := d.Exec(`UPDATE social_prefs SET discord_status = ? WHERE user_id = 'u1'`, bad); err == nil {
			t.Errorf("discord_status %v accepted", bad)
		}
	}
}

func TestMigration0047RollbackByHand(t *testing.T) {
	ctx := context.Background()
	d := openAtVersion(t, discordStatusVersion)
	mustExec(t, d, `INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES ('u1', 'Ana', 1, 1)`)
	mustExec(t, d, `INSERT INTO social_prefs (user_id, presence, requests, discord_status, updated_at) VALUES ('u1', 'friends', 'played_with', 1, 1)`)
	mustExec(t, d, `ALTER TABLE social_prefs DROP COLUMN discord_status`)
	mustExec(t, d, `DELETE FROM schema_migrations WHERE version = ?`, discordStatusVersion)
	if v, _ := currentSchemaVersion(ctx, d); v >= discordStatusVersion {
		t.Fatalf("after the rollback the version is %d, want below %d", v, discordStatusVersion)
	}
	if err := migrate(ctx, d); err != nil {
		t.Fatalf("roll forward again: %v", err)
	}
	var on int
	if err := d.QueryRow(`SELECT discord_status FROM social_prefs WHERE user_id = 'u1'`).Scan(&on); err != nil {
		t.Fatal(err)
	}
	if on != 0 {
		t.Errorf("after the round trip discord_status is %d, want off", on)
	}
}
