package actions

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9501: a player who has left the game only watches it.

// Every verb is refused for a seat that is out, and none changes the game,
// except the few eliminatedSeatActions names. A new verb is refused by
// default, so this holds for it too.
func TestAnEliminatedSeatMayNotAct(t *testing.T) {
	for _, typ := range Types() {
		if _, ok := eliminatedSeatActions[typ]; ok {
			continue
		}
		r := newGateRoles(t)
		if err := r.g.Concede(r.other.ID); err != nil {
			t.Fatal(err)
		}
		events := len(r.g.Snapshot().Events)
		a := Action{Type: typ, Player: r.other.ID, Caller: r.other.ID, Params: params(t, map[string]any{})}
		if err := Dispatch(r.g, a); !errors.Is(err, game.ErrPlayerEliminated) {
			t.Errorf("%s from a seat that is out: %v, want ErrPlayerEliminated", typ, err)
		}
		if n := len(r.g.Snapshot().Events); n != events {
			t.Errorf("%s from a seat that is out logged %d events", typ, n-events)
		}
	}
}

// The verbs the issue names are refused by the game itself as well, so an
// admin's or a bot's action for the seat is no way round.
func TestTheGameRefusesToActForAnEliminatedPlayer(t *testing.T) {
	r := newGateRoles(t)
	if _, err := r.g.StartVote(r.active.ID, "Monarchy?", []string{"yes", "no"}); err != nil {
		t.Fatal(err)
	}
	if err := r.g.SetPromise(r.other.ID, r.active.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := r.g.Concede(r.other.ID); err != nil {
		t.Fatal(err)
	}
	out := r.other.ID
	promise := func(from, to uuid.UUID) map[string]any {
		return map[string]any{"from": from.String(), "to": to.String(), "count": 2}
	}
	for _, c := range []struct {
		name   string
		typ    Type
		params map[string]any
	}{
		{"draw", TypeDrawCard, nil},
		{"untap all", TypeUntapAll, nil},
		{"shuffle", TypeShuffleLibrary, nil},
		{"mulligan", TypeMulligan, map[string]any{"hand_size": 7}},
		{"start a vote", TypeStartVote, map[string]any{"topic": "x", "options": []string{"a", "b"}}},
		{"cast a vote", TypeCastVote, map[string]any{"option": 0}},
		{"promise something", TypeSetPromise, promise(out, r.active.ID)},
		{"be promised something", TypeSetPromise, promise(r.active.ID, out)},
	} {
		a := Action{Type: c.typ, Player: out, Admin: true, Params: params(t, c.params)}
		if err := Dispatch(r.g, a); !errors.Is(err, game.ErrPlayerEliminated) {
			t.Errorf("%s, sent by the admin: %v, want ErrPlayerEliminated", c.name, err)
		}
	}
	var n int
	r.g.ReadSnapshot(func() { n = r.g.Promises[game.PromiseKey{From: out, To: r.active.ID}] })
	if n != 1 {
		t.Errorf("a promise made before leaving is now %d, want 1", n)
	}
}

// What a seat that is out keeps: its preferences, and the table's settings
// for a host. An admin seated there still repairs other seats' cards.
func TestWhatAnEliminatedSeatMayStillSend(t *testing.T) {
	r := newGateRoles(t)
	if err := r.g.Concede(r.other.ID); err != nil {
		t.Fatal(err)
	}
	for typ, p := range map[Type]any{
		TypeSetTriggerOrderPreference: map[string]any{"trigger_order": "always"},
		TypeForgetTriggerOrder:        map[string]any{},
		TypeConcede:                   map[string]any{},
	} {
		err := Dispatch(r.g, Action{Type: typ, Player: r.other.ID, Caller: r.other.ID, Params: params(t, p)})
		if (typ == TypeConcede) != errors.Is(err, game.ErrPlayerEliminated) || (typ != TypeConcede && err != nil) {
			t.Errorf("%s: %v", typ, err)
		}
	}
	tap := Action{Type: TypeTap, Caller: r.other.ID, Admin: true, Params: params(t, map[string]any{"instance_id": r.affectedCard})}
	if err := Dispatch(r.g, tap); err != nil {
		t.Errorf("an admin whose own seat is out may not tap a card: %v", err)
	}
	tap.Admin = false
	if err := Dispatch(r.g, tap); !errors.Is(err, game.ErrPlayerEliminated) {
		t.Errorf("tap: %v, want ErrPlayerEliminated", err)
	}
}
