package aiseat

import (
	"io"
	"log/slog"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// announce_race_internal_test.go pins #10107: the runner's chat and
// state fan-out ran beside an undo's RestoreFrom, which rewrites the
// whole Game under its write lock. announce read r.room.Game.ID with no
// lock, and `-race` caught it in the lobby's draft test. Every fan-out
// now names the table by r.room.ID(), fixed when the room was made, and
// the seat's name is read under the game's read lock.

type chatSink struct {
	mu    sync.Mutex
	chats []protocol.ChatPayload
	ids   []uuid.UUID
}

func (c *chatSink) BroadcastState(uuid.UUID, uint64, protocol.GameView) {}

func (c *chatSink) BroadcastChat(id uuid.UUID, msg protocol.ChatPayload) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ids = append(c.ids, id)
	c.chats = append(c.chats, msg)
}

func TestAnnounceDoesNotRaceAnUndoRestore(t *testing.T) {
	g := game.NewGame()
	seat, err := g.AddPlayer("Kess", []game.Card{{Name: "Forest"}})
	if err != nil {
		t.Fatalf("AddPlayer: %v", err)
	}
	room := ws.NewRoom(g, slog.New(slog.NewTextHandler(io.Discard, nil)), "")
	sink := &chatSink{}
	r := &Runner{
		room: room,
		seat: seat.ID,
		cfg:  Config{Narrate: true}.withDefaults(),
		bc:   sink,
		log:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	snap := g.Clone()

	const n = 200
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range n {
			g.WithWriteLock(func() { g.RestoreFrom(snap) })
		}
	}()
	go func() {
		defer wg.Done()
		for range n {
			r.narrate("Cast Grizzly Bears", "a body on the board")
		}
	}()
	wg.Wait()

	sink.mu.Lock()
	defer sink.mu.Unlock()
	if len(sink.chats) != n {
		t.Fatalf("announced %d lines, want %d", len(sink.chats), n)
	}
	for i, c := range sink.chats {
		if sink.ids[i] != room.ID() || c.AuthorName != "Kess" {
			t.Fatalf("line %d: game %v author %q, want %v %q", i, sink.ids[i], c.AuthorName, room.ID(), "Kess")
		}
	}
}
