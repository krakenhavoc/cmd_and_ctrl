package ws

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/contain"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestEvictSpectatorWhileItsFrameIsBeingAnswered: EvictSpectator closes
// the client's send channel from the lobby's goroutine while the read
// pump may be half way through a frame. The reply must be dropped. It
// used to be a send on a closed channel, and the containment's own error
// reply then panicked again outside the recover, which ended the process
// and every table on it.
func TestEvictSpectatorWhileItsFrameIsBeingAnswered(t *testing.T) {
	t.Cleanup(contain.Enable())
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	hub := NewHub(log)

	// The clock is what allowChat reads, on the read pump. Armed, it
	// holds the pump inside the frame until the eviction is done.
	start := time.Now()
	var armed atomic.Bool
	entered, release := make(chan struct{}), make(chan struct{})
	hub.clock = func() time.Time {
		if armed.CompareAndSwap(true, false) {
			close(entered)
			<-release
		}
		return start
	}

	room := NewRoom(game.NewGame(), log, "")
	hub.SetRoom(room)
	spectator := uuid.New()
	hub.SetAuthorizer(UpgradeAuthorizerFunc(func(*http.Request) (Binding, error) {
		return Binding{GameID: room.ID(), ReadOnly: true, SpectatorID: spectator}, nil
	}))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", hub.ServeWS)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	conn := dial(t, "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws")
	defer func() { _ = conn.Close() }()
	if f := readFrame(t, conn); f.Kind != protocol.KindSnapshot {
		t.Fatalf("first frame is %q, want a snapshot", f.Kind)
	}
	chat := func() {
		sendFrame(t, conn, protocol.Frame{V: protocol.Version, Kind: protocol.KindChat, ID: uuid.NewString(), Payload: json.RawMessage(`{"text":"hi"}`)})
	}
	// Spend the burst, so the next line is answered with rate_limited.
	for range chatBurst {
		chat()
		if f := readFrame(t, conn); f.Kind != protocol.KindChat {
			t.Fatalf("got %q, want the chat line back", f.Kind)
		}
	}
	armed.Store(true)
	chat()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the read pump never reached the chat limit")
	}
	if n := hub.EvictSpectator(room.ID(), spectator); n != 1 {
		t.Fatalf("EvictSpectator closed %d sockets, want 1", n)
	}
	close(release)

	// Shutdown returns once both pumps have exited.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	hub.Shutdown(ctx)
	if ctx.Err() != nil {
		t.Fatal("the evicted spectator's pumps did not exit")
	}
	if room.ClosedByPanic() || room.panics != 0 {
		t.Fatalf("the table was charged %d panics for an eviction", room.panics)
	}
}
