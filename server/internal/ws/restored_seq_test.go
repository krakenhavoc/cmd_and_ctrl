package ws

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestFirstFrameSaysWhereTheTableCameBack: a client that returns after
// the restored table has been played on is told the seq it came back at.
// The frame's own seq no longer shows that anything was lost.
func TestFirstFrameSaysWhereTheTableCameBack(t *testing.T) {
	dir := t.TempDir()
	g := newPersistGame(t)
	room := restoreTestManager(t, dir).Create(g)
	setLife(t, room, g.Seats[0].ID, 30)

	first := func(r *Room) protocol.SnapshotPayload {
		t.Helper()
		hub := NewHub(slog.New(slog.NewTextHandler(io.Discard, nil)))
		hub.SetRoom(r)
		srv := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
		defer srv.Close()
		conn := dialAs(t, "ws"+strings.TrimPrefix(srv.URL, "http"), r.Game.Seats[1].ID)
		defer conn.Close()
		f := readRawFrame(t, conn)
		var p protocol.SnapshotPayload
		if err := json.Unmarshal(f.Payload, &p); err != nil || f.Kind != protocol.KindSnapshot {
			t.Fatalf("first frame = %s (%v), want a snapshot", f.Kind, err)
		}
		return p
	}
	if p := first(room); p.RestoredSeq != 0 {
		t.Errorf("a table never restored says restored_seq %d", p.RestoredSeq)
	}

	at := restoreFileSeq(t, dir, g.ID)
	mgr := restoreTestManager(t, dir)
	mgr.RestoreRooms()
	back := mgr.Get(g.ID)
	if back == nil {
		t.Fatal("the table did not come back")
	}
	for life := 29; life > 25; life-- {
		setLife(t, back, g.Seats[0].ID, life)
	}
	if p := first(back); p.RestoredSeq != at || p.Seq != at+4 || p.Generation == 0 {
		t.Errorf("first frame: restored_seq %d seq %d generation %d, want %d, %d and not 0", p.RestoredSeq, p.Seq, p.Generation, at, at+4)
	}
}
