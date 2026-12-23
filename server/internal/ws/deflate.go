package ws

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/metrics"
)

// deflate.go: permessage-deflate behind CMDCTRL_WS_DEFLATE (ADR 0205
// delivery step 2, #7512). Compression is negotiated per connection: a
// browser offers it and gets it, and a client that does not ask (the
// MCP seat, gamecli) keeps the plain frames it gets today.

// deflateLevel is the compress/flate level: on real boards level 1 cut
// the bytes about as well as 6 for a fraction of the CPU
// (BenchmarkBroadcastDeflate).
const deflateLevel = 1

// SetDeflate switches the offer of permessage-deflate. Call it before
// the hub serves: open connections keep what they negotiated.
func (h *Hub) SetDeflate(on bool) {
	h.deflate = on
	h.upgrader.EnableCompression = on
}

// upgrade is every WebSocket upgrade the hub makes. With compression on
// it sets the level and counts the bytes that reach the socket; off, the
// connection is exactly gorilla's.
func (h *Hub) upgrade(w http.ResponseWriter, r *http.Request) (*websocket.Conn, error) {
	if !h.deflate {
		return h.upgrader.Upgrade(w, r, nil)
	}
	conn, err := h.upgrader.Upgrade(wireCounter{w}, r, nil)
	if err != nil {
		return nil, err
	}
	if err := conn.SetCompressionLevel(deflateLevel); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

// wireCounter hands the upgrader a socket that counts what is written.
type wireCounter struct{ http.ResponseWriter }

func (w wireCounter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, brw, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err != nil {
		return nil, nil, err
	}
	return wireConn{conn}, brw, nil
}

type wireConn struct{ net.Conn }

func (c wireConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	metrics.WSWireBytes(n)
	return n, err
}

// outFrame is one queued frame. prepared is set on a frame shared by
// several connections while compression is on, so it is deflated once
// however many of them negotiated it.
type outFrame struct {
	raw      []byte
	prepared *websocket.PreparedMessage
}

// sharedFrame wraps a frame that several connections will be sent. The
// deflate itself runs in the first write pump to need it, never under
// the hub's lock.
func (h *Hub) sharedFrame(raw []byte) outFrame {
	f := outFrame{raw: raw}
	if h.deflate && raw != nil {
		// An error leaves prepared nil, and each write pump then sends
		// raw itself.
		f.prepared, _ = websocket.NewPreparedMessage(websocket.TextMessage, raw)
	}
	return f
}

func (f outFrame) writeTo(conn *websocket.Conn) error {
	if f.prepared != nil {
		return conn.WritePreparedMessage(f.prepared)
	}
	return conn.WriteMessage(websocket.TextMessage, f.raw)
}

// readMessage reads one message of at most maxMessageSize. The
// connection's own read limit counts bytes on the wire, so a small
// compressed frame could otherwise inflate without bound.
func readMessage(conn *websocket.Conn) ([]byte, error) {
	_, r, err := conn.NextReader()
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(r, maxMessageSize+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxMessageSize {
		_ = conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseMessageTooBig, ""),
			time.Now().Add(writeWait),
		)
		return nil, websocket.ErrReadLimit
	}
	return raw, nil
}
