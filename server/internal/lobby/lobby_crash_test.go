package lobby

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestUnstartedTableSurvivesACrash: the seats of a table that has not
// started are written to the database as they change, so its restore point
// may not lag behind them. After a crash the two disagreed: a player who
// had just sat down was listed and could neither open the table nor be
// started with, and one who had just left was dealt into the game.
func TestUnstartedTableSurvivesACrash(t *testing.T) {
	dir := t.TempDir()
	l, mgr := newDurableLobby(t, dir)
	// Nothing after the first write is due before the crash.
	mgr.SetRestorePointInterval(time.Hour)

	meta, err := l.Create("Crash")
	if err != nil {
		t.Fatal(err)
	}
	sit := func(name string) uuid.UUID {
		t.Helper()
		_, id, err := l.Join(meta.ID, meta.InviteToken, name)
		if err != nil {
			t.Fatalf("join %s: %v", name, err)
		}
		if _, err := l.SetDeck(meta.ID, id, name+"'s deck", botDeck(20)); err != nil {
			t.Fatalf("deck for %s: %v", name, err)
		}
		return id
	}
	alice := sit("Alice")
	bob := sit("Bob")
	carol := sit("Carol")
	if _, err := l.RemoveSeat(meta.ID, bob); err != nil {
		t.Fatalf("remove Bob: %v", err)
	}

	// --- the crash: no shutdown flush -----------------------------
	l2, _ := newDurableLobby(t, dir)
	if n := l2.RestoreFromDisk(quietLogger()); n != 1 {
		t.Fatalf("restored %d games, want 1", n)
	}
	back, err := l2.Get(meta.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Players) != 2 {
		t.Fatalf("seat list = %+v, want Alice and Carol", back.Players)
	}
	for _, p := range back.Players {
		if !p.DeckUploaded {
			t.Errorf("%s came back without the deck they had loaded", p.Name)
		}
	}
	g := l2.RoomOf(meta.ID).Game
	for name, id := range map[string]uuid.UUID{"Alice": alice, "Carol": carol} {
		if g.PlayerByID(id) == nil {
			t.Errorf("%s is on the seat list but not in the game", name)
		}
	}
	if g.PlayerByID(bob) != nil {
		t.Error("Bob left the table and is still in the game")
	}
	if _, err := l2.Start(meta.ID); err != nil {
		t.Errorf("start after the crash: %v", err)
	}
}

// TestSeatGivenUpBeforeACrashStaysGivenUp is the other direction: the
// restore point on disk holds the seat, and the player leaves just before
// the crash.
func TestSeatGivenUpBeforeACrashStaysGivenUp(t *testing.T) {
	dir := t.TempDir()
	l, _ := newDurableLobby(t, dir)
	meta, err := l.Create("Crash")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := l.Join(meta.ID, meta.InviteToken, "Alice"); err != nil {
		t.Fatal(err)
	}
	_, bob, err := l.Join(meta.ID, meta.InviteToken, "Bob")
	if err != nil {
		t.Fatal(err)
	}
	l.RoomOf(meta.ID).SetRestorePointInterval(time.Hour)
	if _, err := l.LeaveSeat(meta.ID, bob); err != nil {
		t.Fatalf("Bob leaves: %v", err)
	}

	l2, _ := newDurableLobby(t, dir)
	if n := l2.RestoreFromDisk(quietLogger()); n != 1 {
		t.Fatalf("restored %d games, want 1", n)
	}
	if l2.RoomOf(meta.ID).Game.PlayerByID(bob) != nil {
		t.Error("Bob left the table and is still in the game")
	}
}
