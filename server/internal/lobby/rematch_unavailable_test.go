package lobby

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9637: the view says when a rematch can only be refused, so the results
// screen shows no button for it.

func rematchUnavailable(l *Lobby, id, viewer uuid.UUID) bool {
	return l.RoomOf(id).ViewFor(viewer.String()).RematchUnavailable
}

// A table that started before a restart has no decks any more, whether it
// ended before the restart or after it. One still in the lobby keeps its
// decks when it starts.
func TestARestoredTableSaysNoRematchIsPossible(t *testing.T) {
	dir := t.TempDir()
	l1, _ := newDurableLobby(t, dir)
	table := func(name string, start bool) (GameMeta, []uuid.UUID) {
		meta, err := l1.CreateBy(name, uuid.Nil)
		if err != nil {
			t.Fatal(err)
		}
		var ids []uuid.UUID
		for _, n := range []string{"Ann", "Bob"} {
			_, id, err := l1.Join(meta.ID, meta.InviteToken, n)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := l1.SetDeck(meta.ID, id, "deck", botDeck(30)); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, id)
		}
		if start {
			if _, err := l1.Start(meta.ID); err != nil {
				t.Fatal(err)
			}
		}
		return meta, ids
	}
	end := func(l *Lobby, meta GameMeta, loser uuid.UUID) {
		t.Helper()
		room := l.RoomOf(meta.ID)
		if _, _, err := room.Apply(loser, func() error { return room.Game.Concede(loser) }); err != nil {
			t.Fatal(err)
		}
		if room.Game.CurrentState() != game.StateEnded {
			t.Fatal("the game did not end")
		}
	}
	ended, endedSeats := table("ended", true)
	end(l1, ended, endedSeats[1])
	playing, playingSeats := table("playing", true)
	waiting, waitingSeats := table("waiting", false)
	for _, m := range []GameMeta{ended, playing, waiting} {
		if rematchUnavailable(l1, m.ID, uuid.Nil) {
			t.Errorf("%s: no rematch possible before the restart", m.Name)
		}
	}
	for _, m := range []GameMeta{ended, playing, waiting} {
		l1.RoomOf(m.ID).FlushRestorePoint()
	}

	l2, _ := newDurableLobby(t, dir)
	if n := l2.RestoreFromDisk(quietLogger()); n != 3 {
		t.Fatalf("restored %d tables, want 3", n)
	}
	end(l2, playing, playingSeats[1])
	for m, seat := range map[*GameMeta]uuid.UUID{&ended: endedSeats[0], &playing: playingSeats[0]} {
		if !rematchUnavailable(l2, m.ID, seat) {
			t.Errorf("%s: the view still offers a rematch", m.Name)
		}
		if _, err := l2.OfferRematch(m.ID, seat); !errors.Is(err, ErrRematchUnavailable) {
			t.Errorf("%s: OfferRematch: %v, want ErrRematchUnavailable", m.Name, err)
		}
	}
	if _, err := l2.Start(waiting.ID); err != nil {
		t.Fatal(err)
	}
	end(l2, waiting, waitingSeats[1])
	if rematchUnavailable(l2, waiting.ID, waitingSeats[0]) {
		t.Error("a table started after the restart says it cannot be rematched")
	}
	if _, err := l2.OfferRematch(waiting.ID, waitingSeats[0]); err != nil {
		t.Errorf("a rematch of the table started after the restart: %v", err)
	}
}

// Four hours after the end the decks go, and the results screen is told.
func TestReleasedDecksSayNoRematchIsPossible(t *testing.T) {
	rt := finishedTable(t, []string{"Alice", "Bob"}, false, "Alice")
	alice := rt.seats["Alice"].PlayerID
	if rematchUnavailable(rt.s.l, rt.meta.ID, alice) {
		t.Fatal("no rematch possible right after the end")
	}
	rt.s.l.mu.Lock()
	entry := rt.s.l.games[rt.meta.ID]
	rt.s.l.mu.Unlock()
	seq := entry.room.Seq()
	rt.s.l.releaseRematchDecks(entry)
	if !rematchUnavailable(rt.s.l, rt.meta.ID, alice) || entry.room.Seq() <= seq {
		t.Error("the results screen was not told that the decks are gone")
	}

	// An offer already made keeps its decks.
	rt2 := finishedTable(t, []string{"Alice", "Bob"}, false, "Alice")
	rt2.offer(t, "Alice")
	rt2.s.l.mu.Lock()
	entry = rt2.s.l.games[rt2.meta.ID]
	rt2.s.l.mu.Unlock()
	rt2.s.l.releaseRematchDecks(entry)
	if rematchUnavailable(rt2.s.l, rt2.meta.ID, rt2.seats["Bob"].PlayerID) {
		t.Error("an open offer was marked unavailable")
	}
}
