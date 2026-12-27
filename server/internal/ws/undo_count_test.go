package ws

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// undo_count_test.go — #8911: the undone game's own count of undos left was
// restored with it, so each undo handed the last one back and a limit above
// 1 never ran out.

func undoCountRoom(t *testing.T, limit int) (*Room, *game.Game) {
	t.Helper()
	room, _ := newBundleRoom(t)
	setUndoLimit(t, room.Game, limit)
	return room, room.Game
}

func setUndoLimit(t *testing.T, g *game.Game, limit int) {
	t.Helper()
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{UndoLimit: &limit}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
}

func gainLife(t *testing.T, room *Room, seat uuid.UUID) {
	t.Helper()
	if _, _, err := room.Apply(seat, func() error { _, err := room.Game.ChangePlayerLife(seat, 1); return err }); err != nil {
		t.Fatalf("Apply: %v", err)
	}
}

func mustUndo(t *testing.T, room *Room, caller uuid.UUID) {
	t.Helper()
	if _, _, err := room.Undo(caller); err != nil {
		t.Fatalf("Undo: %v", err)
	}
}

func wantUndos(t *testing.T, g *game.Game, seat, want int) {
	t.Helper()
	if n := undosRemaining(g, seat); n != want {
		t.Errorf("seat %d has %d undos left, want %d", seat, n, want)
	}
}

func TestUndoLimitAboveOneRunsOut(t *testing.T) {
	for _, limit := range []int{1, 2, 3} {
		room, g := undoCountRoom(t, limit)
		a := g.Seats[0].ID
		life := lifeIn(g, a)
		for range 5 {
			gainLife(t, room, a)
		}
		for i := range limit {
			mustUndo(t, room, a)
			wantUndos(t, g, 0, limit-1-i)
		}
		if _, _, err := room.Undo(a); !errors.Is(err, game.ErrNoUndosRemaining) {
			t.Errorf("limit %d: undo %d = %v, want ErrNoUndosRemaining", limit, limit+1, err)
		}
		if got := lifeIn(g, a); got != life+5-limit {
			t.Errorf("limit %d: life %d, want %d", limit, got, life+5-limit)
		}
	}
}

// An undo costs nobody but its caller, and hands nobody theirs back: not
// the seat's own (an admin's undo, a free one), not another seat's.
func TestUndoLeavesEveryOtherCountAlone(t *testing.T) {
	room, g := undoCountRoom(t, 3)
	a, b := g.Seats[0].ID, g.Seats[1].ID
	gainLife(t, room, a)
	gainLife(t, room, a)
	gainLife(t, room, a)
	gainLife(t, room, b)
	mustUndo(t, room, b)
	wantUndos(t, g, 1, 2)
	mustUndo(t, room, a)
	wantUndos(t, g, 0, 2)
	wantUndos(t, g, 1, 2)
	mustUndo(t, room, uuid.Nil)
	wantUndos(t, g, 0, 2)
	wantUndos(t, g, 1, 2)
	if _, _, err := room.ApplyBundle(Bundle{
		Steps:    []func() error{func() error { _, err := g.ChangePlayerLife(a, -1); return err }},
		FreeUndo: true,
	}); err != nil {
		t.Fatalf("ApplyBundle: %v", err)
	}
	mustUndo(t, room, a)
	wantUndos(t, g, 0, 2)
	wantUndos(t, g, 1, 2)
}

// A new limit refreshes every seat, and undoing an action from before the
// change does not take the refresh back.
func TestUndoKeepsTheCountANewLimitGave(t *testing.T) {
	room, g := undoCountRoom(t, 1)
	a := g.Seats[0].ID
	gainLife(t, room, a)
	gainLife(t, room, a)
	mustUndo(t, room, a)
	wantUndos(t, g, 0, 0)
	setUndoLimit(t, g, 3)
	mustUndo(t, room, a)
	wantUndos(t, g, 0, 2)
	wantUndos(t, g, 1, 3)
}

// The turn change refilled the next seat. Undoing the pass keeps what each
// seat has now, and the turn beginning again refills it as it always does.
func TestUndoAcrossATurnChangeKeepsTheLiveCounts(t *testing.T) {
	room, g := undoCountRoom(t, 2)
	active := g.Turn.ActiveSeat
	caller := g.Seats[active].ID
	next := (active + 1) % len(g.Seats)
	if err := g.SpendUndo(g.Seats[next].ID); err != nil {
		t.Fatalf("SpendUndo: %v", err)
	}
	pass := func() {
		t.Helper()
		if _, _, err := room.Apply(caller, g.PassTurn); err != nil {
			t.Fatalf("PassTurn: %v", err)
		}
	}
	pass()
	wantUndos(t, g, next, 2)
	mustUndo(t, room, caller)
	if g.Turn.ActiveSeat != active {
		t.Fatal("the pass was not undone")
	}
	wantUndos(t, g, active, 1)
	wantUndos(t, g, next, 2)
	pass()
	wantUndos(t, g, active, 1)
	wantUndos(t, g, next, 2)
}

// A bundle that fails is rolled back whole, a refill it made included: it
// never happened, so it is not an undo.
func TestARolledBackBundlePutsTheCountsBack(t *testing.T) {
	room, g := undoCountRoom(t, 2)
	next := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	if err := g.SpendUndo(g.Seats[next].ID); err != nil {
		t.Fatalf("SpendUndo: %v", err)
	}
	if _, _, err := room.ApplyBundle(Bundle{Steps: []func() error{g.PassTurn, func() error { return errors.New("boom") }}}); err == nil {
		t.Fatal("the bundle did not fail")
	}
	wantUndos(t, g, next, 1)
}
