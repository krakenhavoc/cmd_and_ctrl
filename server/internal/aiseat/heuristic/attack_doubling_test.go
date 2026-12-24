package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_doubling_test.go is #7653's Config.PriceAttackDoubling
// (judged-7ea176bd-609-s2, Kalonian Hydra).
func TestCastCountsItsAttacksDoubling(t *testing.T) {
	hydra := creature(cardID(1), 0, "Hydra", 0, 0, keywords("trample"), func(c *protocol.CardView) {
		c.ManaCost = "{3}{G}{G}"
		c.Purpose = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", Amount: 4}}}
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Double the +1/+1 counters on each creature you control",
			Purpose: &protocol.PurposeView{Fires: "self_attacks", DoublesTeamCounters: true}}}
	})
	off := heuristic.DefaultConfig()
	off.PriceAttackDoubling = false
	price := func(pol *heuristic.Policy, counters int) float64 {
		sage := creature(cardID(2), 0, "Sage", 1+counters, 2+counters, func(c *protocol.CardView) {
			c.Counters = map[string]int{"+1/+1": counters}
		})
		v := newView([]protocol.PlayerView{newSeat(0, withHand(hydra)), newSeat(1)},
			withBattlefield(append(forests(5, 20), sage)...), withTurn(9, 0, "precombat_main"))
		return valueOf(t, pol, v, 1, passMove(0), castMove(t, 0, cardID(1), "Cast Hydra"))
	}
	on, was := price(heuristic.New(), 0), price(heuristic.NewWithConfig(off), 0)
	if on < was+2 {
		t.Errorf("the doubling of the Hydra's own four counters adds %.2f, want at least 2", on-was)
	}
	if team := price(heuristic.New(), 3); team <= on {
		t.Errorf("with three counters on another creature it scored %.2f, want more than %.2f", team, on)
	}
}
