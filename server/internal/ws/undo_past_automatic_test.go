package ws

import (
	"encoding/json"
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8909 (ADR 0009, amendment of 2026-12-27): the player's Undo takes back
// the passes their client made by itself and the move under them, for one
// undo.

// On the wire: a move, the automatic pass after it, and one Undo.
func TestUndoTakesBackTheMoveUnderAnAutomaticPass(t *testing.T) {
	for _, tc := range []struct {
		name         string
		pass, undo   string
		hand, holder int
	}{
		{"both go", `{"automatic":true}`, `{"past_automatic":true}`, 7, 0},
		{"the pass line's Undo takes back the pass", `{"automatic":true}`, ``, 8, 0},
		{"a pass the player clicked is a move", ``, `{"past_automatic":true}`, 8, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wsURL, g, cleanup := newE2EServer(t)
			defer cleanup()
			for range 20 {
				if g.Turn.PriorityHolder == 0 && g.Turn.Step == game.StepPrecombatMain {
					break
				}
				if _, err := g.AdvanceStep(); err != nil {
					t.Fatal(err)
				}
			}
			me := g.Seats[0].ID
			conn := dialAs(t, wsURL, me)
			defer conn.Close()
			readNextFrame(t, conn)
			before := handSize(g, 0)

			sendActionAndWait(t, conn, protocol.ActionPayload{Type: "draw_card", Player: me.String()})
			sendActionAndWait(t, conn, protocol.ActionPayload{Type: "pass_priority", Params: json.RawMessage(tc.pass)})
			if g.Turn.PriorityHolder == 0 {
				t.Fatal("the pass did not move priority")
			}
			sendActionAndWait(t, conn, protocol.ActionPayload{Type: "undo", Params: json.RawMessage(tc.undo)})

			if got, want := handSize(g, 0)-before, tc.hand-7; got != want {
				t.Errorf("cards drawn after the undo = %d, want %d", got, want)
			}
			if g.Turn.PriorityHolder != tc.holder {
				t.Errorf("priority holder = %d, want %d", g.Turn.PriorityHolder, tc.holder)
			}
			if n := undosRemaining(g, 0); n != game.DefaultUndoLimit-1 {
				t.Errorf("undos left = %d, want one spent", n)
			}
		})
	}
}

// Where the undo stops: each entry is one life lost by seat 0, so the life
// total says how many were taken back.
func TestUndoPastAutomaticStopsWhereTheMoveIsOutOfReach(t *testing.T) {
	type entry struct {
		seat int
		auto bool
	}
	for _, tc := range []struct {
		name    string
		entries []entry
		taken   int
	}{
		{"a move under one pass", []entry{{0, false}, {0, true}}, 2},
		{"a move under two passes", []entry{{0, false}, {0, true}, {0, true}}, 3},
		{"only the last move", []entry{{0, false}, {0, false}, {0, true}}, 2},
		{"no pass on top", []entry{{0, false}, {0, false}}, 1},
		{"another player's action under the pass", []entry{{0, false}, {1, false}, {0, true}}, 1},
		{"another player's action under two passes", []entry{{1, false}, {0, true}, {0, true}}, 1},
		{"nothing under the pass", []entry{{0, true}}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := seedTestGame(t)
			for _, p := range g.Seats {
				if err := g.KeepHand(p.ID); err != nil {
					t.Fatal(err)
				}
			}
			room := NewRoom(g, slog.New(slog.NewTextHandler(io.Discard, nil)), "")
			me := g.Seats[0].ID
			for _, e := range tc.entries {
				tag := ActionTag{Actor: g.Seats[e.seat].ID, AutoPass: e.auto}
				if _, _, err := room.ApplyAction(tag, func() error {
					_, err := g.ChangePlayerLife(me, -1)
					return err
				}); err != nil {
					t.Fatal(err)
				}
			}
			before := g.Seats[0].Life
			if _, _, err := room.UndoPastAutomaticBy(me, false); err != nil {
				t.Fatal(err)
			}
			if got := g.Seats[0].Life - before; got != tc.taken {
				t.Errorf("took back %d entries, want %d", got, tc.taken)
			}
			if got, want := len(room.undoStack), len(tc.entries)-tc.taken; got != want {
				t.Errorf("undo stack holds %d entries, want %d", got, want)
			}
		})
	}
}

// Another seat still can't take back a move with a pass on top.
func TestUndoPastAutomaticKeepsTheCallerGate(t *testing.T) {
	g := seedTestGame(t)
	room := NewRoom(g, slog.New(slog.NewTextHandler(io.Discard, nil)), "")
	for _, auto := range []bool{false, true} {
		if _, _, err := room.ApplyAction(ActionTag{Actor: g.Seats[0].ID, AutoPass: auto}, func() error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := room.UndoPastAutomaticBy(g.Seats[1].ID, false); !IsErrNotYourUndo(err) {
		t.Fatalf("other seat's undo: %v, want ErrNotYourUndo", err)
	}
	if _, _, err := room.UndoPastAutomaticBy(uuid.Nil, true); err != nil {
		t.Fatalf("admin's undo: %v", err)
	}
	if len(room.undoStack) != 1 {
		t.Fatalf("the admin's undo popped %d entries, want only the pass", 2-len(room.undoStack))
	}
}
