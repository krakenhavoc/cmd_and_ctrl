package ws

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// readCounter counts what a test client's socket receives.
type readCounter struct {
	net.Conn
	n *atomic.Int64
}

func (c readCounter) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.n.Add(int64(n))
	return n, err
}

// deflateServer is a hub behind a real socket, with compression on or
// off, and a dial that reports the negotiated extensions and counts
// the bytes received.
func deflateServer(t *testing.T, on bool) (*Hub, func(offer bool) (*websocket.Conn, string, *atomic.Int64)) {
	t.Helper()
	h := NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.SetDeflate(on)
	srv := httptest.NewServer(http.HandlerFunc(h.ServeWS))
	t.Cleanup(srv.Close)
	return h, func(offer bool) (*websocket.Conn, string, *atomic.Int64) {
		t.Helper()
		n := new(atomic.Int64)
		d := websocket.Dialer{
			EnableCompression: offer,
			NetDial: func(network, addr string) (net.Conn, error) {
				c, err := net.Dial(network, addr)
				return readCounter{c, n}, err
			},
		}
		conn, resp, err := d.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		return conn, resp.Header.Get("Sec-WebSocket-Extensions"), n
	}
}

// TestDeflateIsNegotiatedPerConnection (ADR 0205, #7512): the switch is
// off by default; on, a client that offers permessage-deflate gets its
// frames compressed and one that does not (the MCP seat, gamecli) gets
// plain ones, and both read the same frame.
func TestDeflateIsNegotiatedPerConnection(t *testing.T) {
	if NewHub(nil).upgrader.EnableCompression {
		t.Error("a new hub offers compression; want it off until SetDeflate")
	}
	view := protocol.ViewOfGame(buildTestGame(t, "deflate"))
	raw, err := marshalSnapshotFrame(3, 0, protocol.FilterViewFor(view, protocol.SpectatorViewerID))
	if err != nil {
		t.Fatal(err)
	}
	for _, on := range []bool{false, true} {
		h, dialIt := deflateServer(t, on)
		browser, browserExt, browserN := dialIt(true)
		mcp, mcpExt, mcpN := dialIt(false)
		if got := strings.Contains(browserExt, "permessage-deflate"); got != on {
			t.Errorf("switch %v: a client offering deflate negotiated %q", on, browserExt)
		}
		if mcpExt != "" {
			t.Errorf("switch %v: a client offering nothing negotiated %q", on, mcpExt)
		}
		waitForCount(t, h, 2)
		browserN.Store(0)
		mcpN.Store(0)
		h.broadcastToRoom(uuid.Nil, 3, 0, view)
		for name, conn := range map[string]*websocket.Conn{"browser": browser, "mcp": mcp} {
			_, got, err := conn.ReadMessage()
			if err != nil {
				t.Fatalf("switch %v, %s: %v", on, name, err)
			}
			if !bytes.Equal(got, raw) {
				t.Errorf("switch %v, %s: the frame read is not the frame sent", on, name)
			}
		}
		if n := mcpN.Load(); n < int64(len(raw)) {
			t.Errorf("switch %v: %d bytes for a %d-byte plain frame", on, n, len(raw))
		}
		if n := browserN.Load(); (n*2 < int64(len(raw))) != on {
			t.Errorf("switch %v: %d bytes to the browser for a %d-byte frame", on, n, len(raw))
		}
	}
}

func waitForCount(t *testing.T, h *Hub, n int) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); h.Count() < n; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%d clients connected, want %d", h.Count(), n)
		}
	}
}

// TestBroadcastSharesOnePreparedFrame: with compression on, the
// connections of one viewer share one PreparedMessage, which is what
// makes the deflate once per viewer; off, none is built.
func TestBroadcastSharesOnePreparedFrame(t *testing.T) {
	g := buildTestGame(t, "prepared")
	view := protocol.ViewOfGame(g)
	for _, on := range []bool{false, true} {
		h := NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))
		h.SetDeflate(on)
		a := broadcastClient(h, g.ID, uuid.Nil, false)
		b := broadcastClient(h, g.ID, uuid.Nil, false)
		seat := broadcastClient(h, g.ID, g.Seats[0].ID, false)
		h.broadcastToRoom(g.ID, 1, 0, view)
		fa, fb, fs := <-a.send, <-b.send, <-seat.send
		if (fa.prepared != nil) != on || fa.prepared != fb.prepared {
			t.Errorf("switch %v: two spectators got %p and %p; want one shared when on, none when off", on, fa.prepared, fb.prepared)
		}
		if on && fs.prepared == fa.prepared {
			t.Error("a seat and a spectator share a prepared frame")
		}
	}
}

// TestInflatedFrameIsBounded: a frame small on the wire that inflates
// past maxMessageSize closes the connection as an oversized plain one
// does, instead of being read into memory.
func TestInflatedFrameIsBounded(t *testing.T) {
	_, dialIt := deflateServer(t, true)
	conn, _, _ := dialIt(true)
	if err := conn.WriteMessage(websocket.TextMessage, bytes.Repeat([]byte(" "), 4*maxMessageSize)); err != nil {
		t.Fatal(err)
	}
	_, got, err := conn.ReadMessage()
	var closed *websocket.CloseError
	if !errors.As(err, &closed) || closed.Code != websocket.CloseMessageTooBig {
		t.Errorf("got frame %.80q and error %v; want close %d", got, err, websocket.CloseMessageTooBig)
	}
}
