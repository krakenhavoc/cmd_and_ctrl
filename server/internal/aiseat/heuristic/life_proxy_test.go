package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_proxy_test.go is #7117's Config.LifeProxyUndeclaredOnly and
// Config.LifeChargeReadsAttack (life_proxy.go).

func lifeProxy() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) {
		c.LifeProxyUndeclaredOnly = false
		c.LifeChargeReadsAttack = false
	})
}

const staffRow = "Staff of Compleation: {T}, Pay 4 life: Draw a card"

// staffTable is the bot's own main phase with Staff of Compleation, whose
// row declares a one-card draw, at life, against opposing creatures of
// the given powers at seat 1.
func staffTable(t *testing.T, life int, opp ...int) aiseat.Input {
	t.Helper()
	staff := protocol.CardView{
		InstanceID: cardID(1), Name: "Staff of Compleation", TypeLine: "Artifact",
		Owner: seatID(0).String(), Controller: seatID(0).String(), ManaCost: "{5}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Label: staffRow, Purpose: &protocol.PurposeView{Draws: 1}}},
	}
	bf := []protocol.CardView{staff, land(cardID(10), 0)}
	for i, pw := range opp {
		bf = append(bf, creature(cardID(30+i), 1, "Tarmogoyf", pw, pw+1))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3))},
		withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0), activateMove(t, 0, cardID(1), staffRow, &legal.MoveCost{Life: 4}))
}

// 54508 A T9: 24 life against about 30 power. The draw is not worth the
// 4 life now; with the switches off it was +2.12 at any life.
func TestStaffIsNotActivatedInsideTheComingAttack(t *testing.T) {
	in := staffTable(t, 24, 10, 6, 6, 5, 5)
	if got := chose(t, in, decide(t, lifeProxy(), in)); got != staffRow {
		t.Fatalf("with the switches off chose %q; the test no longer shows the difference", got)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) == staffRow {
		t.Errorf("activated the Staff at 24 life facing 32 power (%q)", d.Reason)
	}
}

// 37 life on an empty board: the card is worth the life.
func TestStaffIsActivatedAtAComfortableLife(t *testing.T) {
	in := staffTable(t, 37)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != staffRow {
		t.Errorf("chose %q (%q), want the Staff's draw at 37 life on an empty board", chose(t, in, d), d.Reason)
	}
}

// The proxy alone: the row's price is the draw less the life, at any
// life with nothing attacking, 4 × LifePayoff below the old one.
func TestDeclaredDrawTakesNoLifeProxy(t *testing.T) {
	in := staffTable(t, 37)
	onlyProxy := withConfig(func(c *heuristic.Config) { c.LifeChargeReadsAttack = false })
	on, off := rankValue(t, onlyProxy, in, staffRow), rankValue(t, lifeProxy(), in, staffRow)
	if want := off - 4*heuristic.DefaultConfig().LifePayoff; !nearly(on, want) {
		t.Errorf("Staff priced %.3f with the proxy withheld, want %.3f (%.3f less the proxy)", on, want, off)
	}
}

func TestBaselineAddsTheLifeProxy(t *testing.T) {
	b, d := heuristic.BaselineConfig(), heuristic.DefaultConfig()
	if b.LifeProxyUndeclaredOnly || b.LifeChargeReadsAttack {
		t.Error("BaselineConfig withholds the life proxy or reads attacks; it is the pre-S66 heuristic")
	}
	if !d.LifeProxyUndeclaredOnly || !d.LifeChargeReadsAttack {
		t.Error("DefaultConfig adds the life proxy to a declared payoff (#7117)")
	}
}
