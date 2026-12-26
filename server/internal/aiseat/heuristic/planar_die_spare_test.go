package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// planar_die_spare_test.go is #8328's Config.RollSpareManaDie
// (planar_die_spare.go).

// spareDieTable is seat 0's own postcombat main phase with an empty
// stack, `untapped` untapped Mountains, the hand given, nothing to do but
// pass, and the planar die at `cost` on offer.
func spareDieTable(t *testing.T, step, cost string, untapped int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(lands(untapped)...), withTurn(8, 0, step))
	return onPlanechase(t, input(0, v, passMove(0)), cost)
}

// Seed 1390000, turn 8: heuristic2 passed its last main phase with 12
// untapped lands under Strixhaven Rivalry and the {1} die on offer.
func TestSpareManaRollsThePaidPlanarDie(t *testing.T) {
	for _, cost := range []string{"{1}", "{2}"} {
		t.Run(cost, func(t *testing.T) {
			in := spareDieTable(t, "postcombat_main", cost, 3)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != "Roll the planar die "+cost {
				t.Fatalf("chose %q (%q), want the paid die with the mana the turn would lose", got, d.Reason)
			}
			off := heuristic.DefaultConfig()
			off.RollSpareManaDie = false
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pass priority" {
				t.Fatalf("RollSpareManaDie off chose %q, want the pass", got)
			}
		})
	}
}

// Each guard keeps the pass.
func TestSpareManaDieGuards(t *testing.T) {
	bolt := protocol.CardView{InstanceID: cardID(40), Name: "Lightning Bolt", Owner: seatID(0).String(),
		Controller: seatID(0).String(), TypeLine: "Instant", ManaCost: "{R}", KnownByYou: true}
	sweepPlane := protocol.CardView{InstanceID: cardID(60), Name: "Astral Arena", TypeLine: "Plane — Kolbahan",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each creature",
			Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{}}}}}
	for _, tc := range []struct {
		name string
		in   func(t *testing.T) aiseat.Input
		// old is one of #8328's two plane gates, which hold only with
		// PriceChaosRows off; chaos_price_test.go has the priced ones.
		old bool
	}{
		{"the first main phase", func(t *testing.T) aiseat.Input { return spareDieTable(t, "precombat_main", "{1}", 3) }, false},
		{"fewer untapped lands than the cost", func(t *testing.T) aiseat.Input { return spareDieTable(t, "postcombat_main", "{2}", 1) }, false},
		{"an instant in hand", func(t *testing.T) aiseat.Input { return spareDieTable(t, "postcombat_main", "{1}", 3, bolt) }, false},
		{"a plane whose row discards the hand", func(t *testing.T) aiseat.Input {
			in := spareDieTable(t, "postcombat_main", "{1}", 3)
			in.View.Planechase.FaceUp = []protocol.CardView{{InstanceID: cardID(61), Name: "Academy at Tolaria West", TypeLine: "Plane — Dominaria",
				AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Discard your hand"}}}}
			return in
		}, true},
		{"a plane that declares a sweep", func(t *testing.T) aiseat.Input {
			in := spareDieTable(t, "postcombat_main", "{1}", 3)
			in.View.Planechase.FaceUp = []protocol.CardView{sweepPlane}
			return in
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.in(t)
			p := heuristic.New()
			if tc.old {
				p = withoutChaosPrice()
			}
			if got := chose(t, in, decide(t, p, in)); got != "Pass priority" {
				t.Fatalf("chose %q, want the pass", got)
			}
		})
	}
}
