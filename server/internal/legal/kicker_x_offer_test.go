package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #8259: a policy's Options.OfferX names smaller X values for a kicker paid
// in mana (Thieving Skydiver's {X}), as #6711's does for a life cost. Each
// one in the open range is offered at the mana that X charges, and the
// engine takes every one of them.
func TestKickedSkydiverIsOfferedAtThePolicysXValues(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	card := handCard(active, game.Card{Name: "Thieving Skydiver", TypeLine: "Creature — Merfolk Rogue",
		ManaCost: "{1}{U}", OracleID: oracleThievingSkydiver, Power: 2, Toughness: 1})
	lands(g, active, "Island", "Island", 6) // {1}{U} + X up to 4
	advanceTo(t, g, game.StepPrecombatMain)

	asked := 0
	opts := legal.Options{OfferX: func(id uuid.UUID, lo, hi int) []int {
		asked++
		if id != card || lo != 1 || hi != 4 {
			t.Errorf("OfferX asked about %v in %d..%d, want the Skydiver in 1..4", id, lo, hi)
		}
		return []int{1, 3, 0, 4, 9, 1}
	}}
	want := map[int]string{0: "{1}{U}", 1: "{2}{U}", 3: "{4}{U}", 4: "{5}{U}"}
	got := map[int]string{}
	moves := legal.EnumerateForWithOptions(g, active.ID, opts)
	for _, m := range castMovesFor(moves, card) {
		x := xValueOf(t, m)
		if _, twice := got[x]; twice {
			t.Errorf("X=%d is offered twice", x)
		}
		if kickedOf(t, m) != (x > 0) {
			t.Errorf("%q is kicked %v at X=%d", m.Label, kickedOf(t, m), x)
		}
		got[x] = m.Cost.Mana
	}
	if asked != 1 {
		t.Errorf("OfferX was asked %d times, want once: the unkicked cast opens no X", asked)
	}
	if len(got) != len(want) {
		t.Errorf("casts at X and mana %v, want %v", got, want)
	}
	for x, mana := range want {
		if got[x] != mana {
			t.Errorf("X=%d charges %q, want %q", x, got[x], mana)
		}
	}
	dispatchAll(t, g, active.ID, moves)

	if n := len(castMovesFor(legal.EnumerateFor(g, active.ID), card)); n > 2 {
		t.Errorf("%d casts without OfferX, want the unkicked one and the largest X", n)
	}
}
