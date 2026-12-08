package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// player_counter_x_test.go — S9-06 (#6479): "Pay X {A}" (Acornelia,
// Fashionable Filcher) is bounded by the seat's counters of the kind, as
// "Pay X {E}" is by its energy, and every move offered is one the
// dispatcher accepts (#544).
func TestPlayerCounterXIsBoundedByTheSeatsCounters(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	src := battlefieldCard(g, active, lcSource(g, active, game.AbilityCost{
		PlayerCounter: &game.PlayerCounterCost{Counter: "acorn", X: true}}))
	advanceTo(t, g, game.StepPrecombatMain)

	var err error
	g.WithWriteLock(func() { err = g.AddPlayerCounterForEffect(active.ID, "acorn", 3) })
	if err != nil {
		t.Fatalf("give acorns: %v", err)
	}
	moves := legal.EnumerateFor(g, active.ID)
	acts := activationsOf(moves, src)
	if len(acts) != 1 {
		t.Fatalf("want one move, got %v", labels(acts))
	}
	var p struct {
		XValue int `json:"x_value"`
	}
	if err := json.Unmarshal(acts[0].Params, &p); err != nil {
		t.Fatal(err)
	}
	if p.XValue != 3 {
		t.Errorf("x_value = %d, want 3 (the seat's acorns)", p.XValue)
	}
	if v := acts[0].Value; v == nil || v.Max == nil || *v.Max != 3 {
		t.Errorf("value = %+v, want an open X up to 3", v)
	}
	dispatchAll(t, g, active.ID, moves)
}
