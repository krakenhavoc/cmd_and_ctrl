package ws

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8774: one seat open on two devices, each passing by itself on the
// snapshot it has. The slower one's pass must not land in a later window
// of the same seat, which skipped a player's whole turn.
func TestStalePassIsRefused(t *testing.T) {
	wsURL, g, room, cleanup := newE2EServerWithRoom(t)
	defer cleanup()
	for range 20 {
		if g.Turn.PriorityHolder >= 0 && g.Turn.Step == game.StepPrecombatMain {
			break
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	seat := g.Seats[g.Turn.PriorityHolder].ID
	conn := dialAs(t, wsURL, seat)
	defer conn.Close()
	readRawFrame(t, conn) // initial snapshot
	seen := room.Seq()

	// The table moves on and the same seat still holds priority: the state
	// a duplicate pass used to be taken in.
	id := sendActionFrame(t, conn, protocol.ActionPayload{Type: "draw_card", Player: seat.String()})
	now := ackAfterSnapshot(t, conn, id, "the move in between").Seq
	if now == seen {
		t.Fatalf("seq did not move from %d", seen)
	}

	id = sendActionFrame(t, conn, protocol.ActionPayload{Type: "pass_priority", IfSeq: &seen})
	f := readRawFrame(t, conn)
	var refusal protocol.ErrorPayload
	if err := json.Unmarshal(f.Payload, &refusal); err != nil {
		t.Fatal(err)
	}
	if f.Kind != protocol.KindError || f.ID != id || refusal.Code != protocol.CodeStaleSeq {
		t.Fatalf("stale pass got %q id=%q %s, want a %s error", f.Kind, f.ID, f.Payload, protocol.CodeStaleSeq)
	}
	if room.Seq() != now {
		t.Fatalf("a refused pass moved the table from seq %d to %d", now, room.Seq())
	}

	// Decided on the current snapshot, the pass is taken.
	id = sendActionFrame(t, conn, protocol.ActionPayload{Type: "pass_priority", IfSeq: &now})
	next := ackAfterSnapshot(t, conn, id, "a pass on the current seq")

	// With no if_seq a pass is held to nothing but priority, as before.
	other := g.Seats[next.Game.Turn.PriorityHolder].ID
	conn2 := dialAs(t, wsURL, other)
	defer conn2.Close()
	readRawFrame(t, conn2)
	id = sendActionFrame(t, conn2, protocol.ActionPayload{Type: "pass_priority"})
	ackAfterSnapshot(t, conn2, id, "a pass with no if_seq")
}
