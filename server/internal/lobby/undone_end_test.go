package lobby

// undone_end_test.go: an ending the admin undid is no longer the game's
// result, and the ending after it is (ADR 0057, ADR 0174).

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestats"
)

// recorded is the ending on the table's games row; winner -1 is none.
func recorded(t *testing.T, l *Lobby, id uuid.UUID) (state, outcome string, winner int, ended bool) {
	t.Helper()
	rec, _, err := l.store.LoadGame(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	winner = -1
	if rec.WinnerSeat != nil {
		winner = *rec.WinnerSeat
	}
	return rec.State, rec.Outcome, winner, rec.EndedAt != nil
}

// awaitWinner waits until the row names winner. The row is written before
// the statistics are queued, under one hold of the lobby's lock, so taking
// that lock afterwards means WaitGameStats has the job to wait for.
func awaitWinner(t *testing.T, l *Lobby, id uuid.UUID, winner int) {
	t.Helper()
	waitFor(t, func() bool { _, _, w, _ := recorded(t, l, id); return w == winner })
	l.MetricsTables()
}

func undoPastTheEnd(t *testing.T, l *Lobby, id uuid.UUID) {
	t.Helper()
	if _, _, err := l.RoomOf(id).UndoBy(uuid.Nil, true); err != nil {
		t.Fatalf("admin undo: %v", err)
	}
}

func otherSeat(t *testing.T, l *Lobby, id, not uuid.UUID) uuid.UUID {
	t.Helper()
	meta, err := l.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range meta.Players {
		if p.PlayerID != not {
			return p.PlayerID
		}
	}
	t.Fatal("no other seat")
	return uuid.Nil
}

// Nobody lists or opens the table here, so it is watchEnd that sees the
// undo and the second ending.
func TestASecondEndingReplacesAnUndoneOne(t *testing.T) {
	l, api, meta, alice := resultsLobby(t, true, 0)
	l.SetGameStats(gamestats.NewSQLStore(l.store.(*SQLStore).db))
	bob := otherSeat(t, l, meta.ID, alice)
	store := l.gameStats
	if store == nil {
		t.Fatal("no stats store")
	}

	concedeSeat(t, l, meta.ID, alice)
	awaitWinner(t, l, meta.ID, 1)
	l.WaitGameStats()
	if rec, err := store.Get(context.Background(), meta.ID); err != nil || rec.Seats[1].Result != gamestats.ResultWin {
		t.Fatalf("first record: %+v, %v", rec.Seats, err)
	}

	undoPastTheEnd(t, l, meta.ID)
	waitFor(t, func() bool { _, _, _, ended := recorded(t, l, meta.ID); return !ended })
	l.MetricsTables() // see awaitWinner
	if state, outcome, w, _ := recorded(t, l, meta.ID); state != string(game.StateActive) || outcome != "" || w != -1 {
		t.Errorf("after the undo the row says %s, outcome %q, winner %d", state, outcome, w)
	}
	l.WaitGameStats()
	if _, err := store.Get(context.Background(), meta.ID); !errors.Is(err, gamestats.ErrNotFound) {
		t.Errorf("the undone ending's statistics are still there: %v", err)
	}
	if len(api.edits) != 1 || !api.edits[0].Withdrawn || api.edits[0].Table != meta.Name {
		t.Fatalf("the post was not withdrawn: %+v", api.edits)
	}

	concedeSeat(t, l, meta.ID, bob)
	awaitWinner(t, l, meta.ID, 0)
	l.WaitGameStats()
	if rec, err := store.Get(context.Background(), meta.ID); err != nil || rec.Seats[0].Result != gamestats.ResultWin {
		t.Errorf("second record: %+v, %v", rec.Seats, err)
	}
	posts, _ := api.snapshot()
	if len(posts) != 1 || len(api.edits) != 2 {
		t.Fatalf("%d posts and %d edits, want 1 and 2", len(posts), len(api.edits))
	}
	if p := api.edits[1]; !p.Corrected || p.Withdrawn || p.Seats[0].Name != "Alice" || p.Seats[0].Result != "win" {
		t.Errorf("the correction says %+v", p)
	}
}

// The lobby may see the undo and the next ending as one change. The lock
// is held so that it does.
func TestASecondEndingIsNoticedWhenTheUndoWasNot(t *testing.T) {
	l, _, meta, alice := resultsLobby(t, false, 0)
	bob := otherSeat(t, l, meta.ID, alice)
	concedeSeat(t, l, meta.ID, alice)
	awaitWinner(t, l, meta.ID, 1)

	room := l.RoomOf(meta.ID)
	l.mu.Lock()
	_, _, err := room.UndoBy(uuid.Nil, true)
	if err == nil {
		_, _, err = room.Apply(bob, func() error { return room.Game.Concede(bob) })
	}
	l.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	awaitWinner(t, l, meta.ID, 0)
}

// A game that is not opted in when it ends again keeps its old post
// withdrawn: the result it named is still not the result.
func TestAWithdrawnPostStaysWithdrawnAfterOptingOut(t *testing.T) {
	l, api, meta, alice := resultsLobby(t, true, 0)
	bob := otherSeat(t, l, meta.ID, alice)
	concedeSeat(t, l, meta.ID, alice)
	awaitWinner(t, l, meta.ID, 1)
	undoPastTheEnd(t, l, meta.ID)
	if _, err := l.SetResults(meta.ID, false); err != nil {
		t.Fatal(err)
	}
	concedeSeat(t, l, meta.ID, bob)
	awaitWinner(t, l, meta.ID, 0)
	l.WaitGameStats()
	if len(api.edits) != 1 || !api.edits[0].Withdrawn {
		t.Errorf("edits: %+v, want the one withdrawal", api.edits)
	}
}
