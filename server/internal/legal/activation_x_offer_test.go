package legal_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #8946: Options.OfferX names more X values for an activation whose X is
// paid in energy alone (Sphinx of the Revelation's "Pay X {E}: Draw X
// cards."), as #6711 and #8259 do for a cast. Each one in the open range is
// offered at the energy that X charges, and the engine takes every one.
func TestEnergyXActivationIsOfferedAtThePolicysXValues(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	src := battlefieldCard(g, active, lcSource(g, active, game.AbilityCost{EnergyX: true}))
	advanceTo(t, g, game.StepPrecombatMain)
	giveEnergy(t, g, active, 5)

	asked := 0
	opts := legal.Options{OfferX: func(id uuid.UUID, lo, hi int) []int {
		asked++
		if id != src || hi != 5 || lo > 1 {
			t.Errorf("OfferX asked about %v in %d..%d, want the source up to 5", id, lo, hi)
		}
		return []int{2, 5, 9, 2, 3}
	}}
	moves := legal.EnumerateForWithOptions(g, active.ID, opts)
	got := map[int]bool{}
	for _, m := range activationsOf(moves, src) {
		x := xValueOf(t, m)
		if got[x] {
			t.Errorf("X=%d is offered twice", x)
		}
		got[x] = true
		if m.Cost == nil || m.Cost.Energy != x {
			t.Errorf("%q costs %+v, want energy %d", m.Label, m.Cost, x)
		}
		if want := fmt.Sprintf(" for X=%d", x); len(m.Label) < len(want) || m.Label[len(m.Label)-len(want):] != want {
			t.Errorf("label %q does not name X=%d", m.Label, x)
		}
	}
	if asked != 1 {
		t.Errorf("OfferX was asked %d times, want once", asked)
	}
	if len(got) != 3 || !got[2] || !got[3] || !got[5] {
		t.Errorf("activations at X %v, want 2, 3 and 5", got)
	}
	dispatchAll(t, g, active.ID, moves)

	if n := len(activationsOf(legal.EnumerateFor(g, active.ID), src)); n != 1 {
		t.Errorf("%d activations without OfferX, want the largest X only", n)
	}
}

// An X paid in life is not the energy case: the policy is not asked, and the
// one largest announcement stands.
func TestLifeXActivationIsNotAskedAboutX(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	src := battlefieldCard(g, active, lcSource(g, active, game.AbilityCost{LifeX: true}))
	advanceTo(t, g, game.StepPrecombatMain)

	opts := legal.Options{OfferX: func(id uuid.UUID, lo, hi int) []int {
		if id == src {
			t.Errorf("OfferX asked about a pay-X-life activation")
		}
		return []int{1}
	}}
	if n := len(activationsOf(legal.EnumerateForWithOptions(g, active.ID, opts), src)); n != 1 {
		t.Errorf("%d activations, want the one largest X", n)
	}
}
