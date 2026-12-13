package db

import (
	"context"
	"testing"
)

// Tests for migration 0046 (friends join or watch, and the fourth DM
// switch, ADR 0213 slice 5): three defaulted on-or-off columns, and the
// hand rollback in docs/environments.md.

// friendsJoinWatchVersion is this migration's number.
const friendsJoinWatchVersion = 46

func TestMigration0046DefaultsOffOnExistingRows(t *testing.T) {
	d := openAtVersion(t, friendsJoinWatchVersion-1)
	mustExec(t, d, `INSERT INTO games (id, name, state, created_at, lfg) VALUES ('g1', 'Friday', 'lobby', 1, 1)`)
	mustExec(t, d, `INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES ('u1', 'Ana', 1, 1)`)
	mustExec(t, d, `INSERT INTO notification_prefs (user_id, turn, table_ready, table_filled, updated_at) VALUES ('u1', 1, 0, 0, 1)`)
	if err := migrate(context.Background(), d); err != nil {
		t.Fatalf("migrate to latest: %v", err)
	}
	var join, watch, lfg, friends, turn int
	if err := d.QueryRow(`SELECT friends_join, friends_watch, lfg FROM games WHERE id = 'g1'`).Scan(&join, &watch, &lfg); err != nil {
		t.Fatal(err)
	}
	if join != 0 || watch != 0 || lfg != 1 {
		t.Errorf("g1 after the migration: friends_join %d friends_watch %d lfg %d, want 0 0 1", join, watch, lfg)
	}
	if err := d.QueryRow(`SELECT friends, turn FROM notification_prefs WHERE user_id = 'u1'`).Scan(&friends, &turn); err != nil {
		t.Fatal(err)
	}
	if friends != 0 || turn != 1 {
		t.Errorf("u1's switches after the migration: friends %d turn %d, want 0 1", friends, turn)
	}
}

func TestMigration0046AcceptsOnlyOnOrOff(t *testing.T) {
	d := openAtVersion(t, 0)
	mustExec(t, d, `INSERT INTO games (id, name, state, created_at) VALUES ('g1', 'A', 'lobby', 1)`)
	mustExec(t, d, `INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES ('u1', 'Ana', 1, 1)`)
	mustExec(t, d, `INSERT INTO notification_prefs (user_id, updated_at) VALUES ('u1', 1)`)
	for _, q := range []string{
		`UPDATE games SET friends_join = ? WHERE id = 'g1'`,
		`UPDATE games SET friends_watch = ? WHERE id = 'g1'`,
		`UPDATE notification_prefs SET friends = ? WHERE user_id = 'u1'`,
	} {
		mustExec(t, d, q, 1)
		mustExec(t, d, q, 0)
		for _, bad := range []any{2, -1, "yes", nil} {
			if _, err := d.Exec(q, bad); err == nil {
				t.Errorf("%s with %v accepted", q, bad)
			}
		}
	}
}

func TestMigration0046RollbackByHand(t *testing.T) {
	ctx := context.Background()
	d := openAtVersion(t, friendsJoinWatchVersion)
	mustExec(t, d, `INSERT INTO games (id, name, state, created_at, friends_join, friends_watch) VALUES ('g1', 'A', 'lobby', 1, 1, 1)`)
	mustExec(t, d, `ALTER TABLE games DROP COLUMN friends_join`)
	mustExec(t, d, `ALTER TABLE games DROP COLUMN friends_watch`)
	mustExec(t, d, `ALTER TABLE notification_prefs DROP COLUMN friends`)
	mustExec(t, d, `DELETE FROM schema_migrations WHERE version = ?`, friendsJoinWatchVersion)
	// The version before is whichever migration came last below this one
	// (numbers may skip one another branch holds).
	if v, _ := currentSchemaVersion(ctx, d); v >= friendsJoinWatchVersion {
		t.Fatalf("after the rollback the version is %d, want below %d", v, friendsJoinWatchVersion)
	}
	if err := migrate(ctx, d); err != nil {
		t.Fatalf("roll forward again: %v", err)
	}
	var join int
	if err := d.QueryRow(`SELECT friends_join FROM games WHERE id = 'g1'`).Scan(&join); err != nil {
		t.Fatal(err)
	}
	if join != 0 {
		t.Errorf("after the round trip friends_join is %d, want off", join)
	}
}
