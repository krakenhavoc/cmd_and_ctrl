package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8170 (data89, seed 8989207 round 11): an attack tax on the bot is priced
// by the attack it stops (attack_tax_cast.go).

func TestIssue8170Switch(t *testing.T) {
	if !heuristic.DefaultConfig().PriceAttackTaxCasts {
		t.Error("want PriceAttackTaxCasts on in DefaultConfig")
	}
	if heuristic.BaselineConfig().PriceAttackTaxCasts {
		t.Error("want PriceAttackTaxCasts off in BaselineConfig")
	}
}

func ghostlyPrison(tax int) protocol.CardView {
	c := engineCard(cardID(1), "Ghostly Prison", "{2}{W}")
	if tax > 0 {
		c.Purpose = &protocol.PurposeView{AttackTaxOnYou: tax}
	}
	return c
}

// taxRank prices the Prison's cast for seat 0 at `life`, with seat 1 holding
// `n` 3/3s and `lands` lands, and seat 0 one 1/1.
func taxRank(t *testing.T, cfg heuristic.Config, prison protocol.CardView, life, n, lands int) float64 {
	t.Helper()
	bf := []protocol.CardView{creature(cardID(60), 0, "Squire", 1, 1)}
	for i := range 5 {
		bf = append(bf, land(cardID(40+i), 0))
	}
	for i := range n {
		bf = append(bf, creature(cardID(70+i), 1, "Bear", 3, 3))
	}
	for i := range lands {
		bf = append(bf, land(cardID(90+i), 1))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(prison), withLife(life)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, prison.InstanceID, "Cast Ghostly Prison"))
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		if r.Index == 1 {
			return r.Value
		}
	}
	t.Fatal("no rank for the cast")
	return 0
}

func TestAttackTaxIsPricedByTheAttackItStops(t *testing.T) {
	on, off := heuristic.DefaultConfig(), heuristic.DefaultConfig()
	off.PriceAttackTaxCasts = false
	bare := taxRank(t, on, ghostlyPrison(0), 20, 6, 4)
	if got := taxRank(t, off, ghostlyPrison(2), 20, 6, 4); !nearly(got, bare) {
		t.Errorf("off, the declared Prison is %.3f, want the bare %.3f", got, bare)
	}
	wide := taxRank(t, on, ghostlyPrison(2), 20, 6, 4)
	if wide <= bare+0.5 {
		t.Errorf("at 20 life against six 3/3s and 4 lands the Prison is %.3f, want well over the bare %.3f", wide, bare)
	}
	if rich := taxRank(t, on, ghostlyPrison(2), 20, 6, 12); rich >= wide {
		t.Errorf("against 12 lands, which pay for every attacker, it is %.3f, want under %.3f", rich, wide)
	}
	if empty := taxRank(t, on, ghostlyPrison(2), 20, 0, 4); !nearly(empty, bare) {
		t.Errorf("against no creatures it is %.3f, want the bare %.3f", empty, bare)
	}
	// Seed 8989207: lethal now, not under the tax.
	if lethal := taxRank(t, on, ghostlyPrison(2), 3, 6, 4); lethal <= wide {
		t.Errorf("at 3 life it is %.3f, want more than at 20 life (%.3f)", lethal, wide)
	}
}

// Seed 8989207, round 11: on 3 life, a tax that stops one opponent's
// lethal attack saves nothing while another opponent's mana pays for a
// lethal attacker anyway.
func TestAttackTaxIsNoLethalSaveWhileAnotherSeatKills(t *testing.T) {
	price := func(richSeat bool) float64 {
		bf := []protocol.CardView{creature(cardID(60), 0, "Squire", 1, 1)}
		for i := range 5 {
			bf = append(bf, land(cardID(40+i), 0))
		}
		// Seat 1: six 3/3s and 2 lands, lethal without the tax, not with it.
		for i := range 6 {
			bf = append(bf, creature(cardID(70+i), 1, "Bear", 3, 3))
		}
		bf = append(bf, land(cardID(90), 1), land(cardID(91), 1))
		if richSeat {
			// Seat 2: a 6/6 flier and 11 lands, lethal through the tax.
			bf = append(bf, creature(cardID(80), 2, "Dragon", 6, 6, func(c *protocol.CardView) { c.Abilities = []string{"flying"} }))
			for i := range 11 {
				bf = append(bf, land(cardID(100+i), 2))
			}
		}
		prison := ghostlyPrison(2)
		v := newView([]protocol.PlayerView{newSeat(0, withHand(prison), withLife(3)), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
		in := input(0, v, passMove(0), castMove(t, 0, prison.InstanceID, "Cast Ghostly Prison"))
		for _, r := range heuristic.NewWithConfig(heuristic.DefaultConfig()).Rank(context.Background(), in) {
			if r.Index == 1 {
				return r.Value
			}
		}
		t.Fatal("no rank for the cast")
		return 0
	}
	alone, beside := price(false), price(true)
	if alone < 10 {
		t.Errorf("the only lethal seat stopped by the tax: %.3f, want a lethal save", alone)
	}
	if beside >= alone || beside > 5 {
		t.Errorf("with another seat lethal through the tax it is %.3f, want far under %.3f", beside, alone)
	}
}
