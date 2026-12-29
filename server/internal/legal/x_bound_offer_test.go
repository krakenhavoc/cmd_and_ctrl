package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #9783: a target set whose mana values the X bounds (Finale of Promise's
// "with mana value X or less") is announced at the largest X the mana
// pays. With the policy naming smaller X values (Options.OfferX), the set
// is offered at the smallest of them its targets meet as well, and the
// engine takes it.
func TestFinaleOfPromiseIsOfferedAtItsTargetsX(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	finale := handCard(active, game.Card{Name: "Finale of Promise", TypeLine: "Sorcery",
		ManaCost: "{X}{R}{R}", OracleID: "d6fafb50-9531-4fbf-bb1e-ebb4dd39281c"})
	cultivate := graveyardCard(active, game.Card{Name: "Cultivate", TypeLine: "Sorcery", ManaCost: "{2}{G}"})
	big := graveyardCard(active, game.Card{Name: "Big Sorcery", TypeLine: "Sorcery", ManaCost: "{4}{R}"})
	lands(g, active, "Mountain", "Mountain", 9) // {R}{R} + X up to 7
	advanceTo(t, g, game.StepPrecombatMain)

	opts := legal.Options{OfferX: func(id uuid.UUID, lo, hi int) []int {
		if id != finale {
			return nil
		}
		return []int{3, 5}
	}}
	got := map[uuid.UUID][]int{}
	for _, m := range castMovesFor(legal.EnumerateForWithOptions(g, active.ID, opts), finale) {
		var p struct {
			Targets []struct {
				ID uuid.UUID `json:"id"`
			} `json:"targets"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		if len(p.Targets) != 1 {
			continue
		}
		got[p.Targets[0].ID] = append(got[p.Targets[0].ID], xValueOf(t, m))
	}
	for id, want := range map[uuid.UUID][]int{cultivate: {7, 3}, big: {7, 5}} {
		if len(got[id]) != len(want) || got[id][0] != want[0] || got[id][1] != want[1] {
			t.Errorf("target %v offered at X %v, want %v", id, got[id], want)
		}
	}
	dispatchAll(t, g, active.ID, legal.EnumerateForWithOptions(g, active.ID, opts))

	// Without the policy's X values, each set is offered at the largest X
	// alone.
	for _, m := range castMovesFor(legal.EnumerateFor(g, active.ID), finale) {
		if x := xValueOf(t, m); x != 7 {
			t.Errorf("%q offered at X=%d without OfferX, want 7", m.Label, x)
		}
	}
}
