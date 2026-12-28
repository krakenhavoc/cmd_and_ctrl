package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #8753: a policy's Options.OfferX names X values for a cycling with {X} in
// its cost (Webstrike Elite), and the engine takes every one. Without a
// policy the row keeps its one move, at the largest X.
func TestWebstrikeElitesCyclingIsOfferedAtThePolicysXValues(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	card := handCard(active, game.Card{Name: "Webstrike Elite", TypeLine: "Creature — Insect Archer",
		ManaCost: "{G}{G}", OracleID: "48a1d55e-0b71-4724-ab2a-6d2c87e86b5b", Power: 3, Toughness: 3})
	lands(g, active, "Forest", "Forest", 6) // {X}{G}{G}: X up to 4
	advanceTo(t, g, game.StepPrecombatMain)

	opts := legal.Options{OfferX: func(id uuid.UUID, lo, hi int) []int {
		if id != card || lo != 0 || hi != 4 {
			t.Errorf("OfferX asked about %v in %d..%d, want the cycling in 0..4", id, lo, hi)
		}
		return []int{3, 0, 4, 9, -1, 3}
	}}
	moves := legal.EnumerateForWithOptions(g, active.ID, opts)
	got := map[int]string{}
	for _, m := range movesOfKindFor(moves, legal.KindActivate, card) {
		x := xValueOf(t, m)
		if _, twice := got[x]; twice {
			t.Errorf("X=%d is offered twice", x)
		}
		got[x] = m.Label
	}
	const row = "Webstrike Elite: Cycling {X}{G}{G} ({X}{G}{G}, Discard this card: Draw a card.)"
	for x, label := range map[int]string{0: row, 3: row + " for X=3", 4: row + " for X=4"} {
		if got[x] != label {
			t.Errorf("X=%d is offered as %q, want %q", x, got[x], label)
		}
	}
	if len(got) != 3 {
		t.Errorf("cycling offered at %v, want X = 0, 3 and 4", got)
	}
	dispatchAll(t, g, active.ID, moves)

	if n := len(movesOfKindFor(legal.EnumerateFor(g, active.ID), legal.KindActivate, card)); n != 1 {
		t.Errorf("%d cycling moves with no policy, want the one at the largest X", n)
	}
}
