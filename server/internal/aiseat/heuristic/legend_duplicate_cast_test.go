package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7936 (data73, seed 7307509, turn 6): the bot controlled an untapped
// Krenko, Mob Boss and cast a second one; the legend rule took one.

// dupLegendRank prices casting a second Krenko from hand for seat 0 with
// five lands and `others` on the battlefield, and passing.
func dupLegendRank(t *testing.T, cfg heuristic.Config, others ...protocol.CardView) (cast, pass float64) {
	t.Helper()
	k := krenkoMob(cardID(3), 0)
	bf := append([]protocol.CardView{}, others...)
	for i := range 5 {
		bf = append(bf, land(cardID(40+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(k), withLife(7)), newSeat(1)},
		withBattlefield(bf...), withTurn(6, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, k.InstanceID, "Cast "+k.Name))
	vals := map[int]float64{}
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		vals[r.Index] = r.Value
	}
	return vals[1], vals[0]
}

func TestSecondCopyOfAControlledLegendKeepsNoBody(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.DuplicateLegendCasts = false
	mine := append([]protocol.CardView{krenkoMob(cardID(1), 0)}, goblins(60, 2, 0)...)

	c, pass := dupLegendRank(t, on, mine...)
	if c > pass {
		t.Errorf("a second Krenko beside its own untapped Krenko: %.2f against pass %.2f, want it kept in hand", c, pass)
	}
	co, passo := dupLegendRank(t, off, mine...)
	if co <= passo {
		t.Fatalf("DuplicateLegendCasts off: %.2f against pass %.2f, the position no longer shows #7936", co, passo)
	}
}

// Guards: an opponent's Krenko, or none, leaves the cast as it was.
func TestDuplicateLegendCastsLeavesOtherCastsAlone(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.DuplicateLegendCasts = false
	for name, others := range map[string][]protocol.CardView{
		"no Krenko out":        goblins(60, 2, 0),
		"an opponent's Krenko": append([]protocol.CardView{krenkoMob(cardID(1), 1)}, goblins(60, 2, 0)...),
	} {
		c, _ := dupLegendRank(t, on, others...)
		co, _ := dupLegendRank(t, off, others...)
		if c != co {
			t.Errorf("%s: the cast is %.2f with DuplicateLegendCasts, %.2f without, want the same", name, c, co)
		}
	}
}
