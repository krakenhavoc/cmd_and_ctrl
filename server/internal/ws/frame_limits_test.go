package ws

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// serveRoom serves room on a fresh hub.
func serveRoom(t *testing.T, room *Room) (string, *Hub) {
	t.Helper()
	hub := NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))
	hub.SetRoom(room)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", hub.ServeWS)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws", hub
}

// limitsServer is a two-seat table whose hub limits run on a frozen
// clock, so nothing refills during a test.
func limitsServer(t *testing.T) (dialSeat func(seat int) *websocket.Conn, hub *Hub, room *Room) {
	t.Helper()
	_, g, room, cleanup := newE2EServerWithRoom(t)
	t.Cleanup(cleanup)
	wsURL, hub := serveRoom(t, room)
	now := time.Now()
	hub.clock = func() time.Time { return now }
	return func(seat int) *websocket.Conn {
		conn := dialAs(t, wsURL, g.Seats[seat].ID)
		t.Cleanup(func() { _ = conn.Close() })
		_ = readSnapshotFrame(t, conn)
		return conn
	}, hub, room
}

func TestChatPastTheBurstIsRefusedPerSeat(t *testing.T) {
	dialSeat, _, room := limitsServer(t)
	a := dialSeat(0)
	for range chatBurst {
		sendChat(t, a, "hi")
		_ = readChatFrame(t, a)
	}
	sendChat(t, a, "one too many")
	if code := errorCode(t, readFrame(t, a)); code != protocol.CodeRateLimited {
		t.Errorf("code %q, want rate_limited", code)
	}
	if n := len(room.RecentChat(100)); n != chatBurst {
		t.Errorf("the table recorded %d lines, want %d", n, chatBurst)
	}
	// Reconnecting buys no fresh burst.
	_ = a.Close()
	again := dialSeat(0)
	sendChat(t, again, "me again")
	if code := errorCode(t, readFrame(t, again)); code != protocol.CodeRateLimited {
		t.Errorf("after reconnecting: code %q, want rate_limited", code)
	}
	// The other seat has its own budget.
	b := dialSeat(1)
	sendChat(t, b, "hello")
	if got := readChatFrame(t, b); got.Text != "hello" {
		t.Errorf("the other seat's line = %q", got.Text)
	}
}

func TestActionsPastTheBurstAreHeldAndNotDropped(t *testing.T) {
	dialSeat, hub, room := limitsServer(t)
	conn := dialSeat(0)
	seat := room.Game.Seats[0]
	key := room.Game.ID.String() + "/" + seat.ID.String()
	for range actionBurst {
		if wait, ok := hub.actionLimit.Reserve(key, 0); !ok || wait != 0 {
			t.Fatalf("the burst was not free: wait %v ok %v", wait, ok)
		}
	}
	start := time.Now()
	sendActionFrame(t, conn, protocol.ActionPayload{Type: "draw_card", Player: seat.ID.String()})
	_ = readSnapshotFrame(t, conn)
	if took, want := time.Since(start), time.Second/actionsPerSecond; took < want {
		t.Errorf("the action applied after %v, want it held for %v", took, want)
	}
	// Debt from many sockets at once: refused, not queued without end.
	for {
		if _, ok := hub.actionLimit.Reserve(key, actionMaxWait); !ok {
			break
		}
	}
	id := sendActionFrame(t, conn, protocol.ActionPayload{Type: "draw_card", Player: seat.ID.String()})
	for {
		f := readFrame(t, conn)
		if f.Kind == protocol.KindAck {
			continue
		}
		if code := errorCode(t, f); code != protocol.CodeRateLimited || f.ID != id {
			t.Errorf("code %q id %q, want rate_limited for %q", code, f.ID, id)
		}
		break
	}
}

func TestLimitKeySeparatesTablesAndPeople(t *testing.T) {
	g1, g2, p, s := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	keys := map[string]bool{}
	for _, c := range []*Client{
		{gameID: g1, playerID: p}, {gameID: g2, playerID: p},
		{gameID: g1, spectatorID: s}, {gameID: g1},
	} {
		keys[c.limitKey()] = true
	}
	if len(keys) != 4 {
		t.Errorf("4 identities share %d keys", len(keys))
	}
}
