package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wan_shi_tong_x_test.go — #8004: Wan Shi Tong, Librarian declares its
// enters trigger's "draw half X cards, rounded down", so the cast is
// priced by its X. Before, X=1 and X=11 were the same +3.30 (bot77's
// seeds 7700401–406), and the bot cast it at X=2 with 11 mana on offer.

func wanShiTong(declared bool) protocol.CardView {
	c := creature(cardID(1), 0, "Wan Shi Tong, Librarian", 1, 1)
	c.ManaCost = "{X}{U}{U}"
	c.Abilities = []string{"flash", "flying", "vigilance"}
	p := &protocol.PurposeView{Answers: &[]string{"makes_blocker"}}
	if declared {
		p.DrawsIsX, p.HalvesX = true, true
	}
	c.Purpose = p
	return c
}

func castWanShiTong(t *testing.T, x int) legal.Move {
	t.Helper()
	return legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: fmt.Sprintf("Cast Wan Shi Tong, Librarian for X=%d", x), Source: uuid.MustParse(cardID(1)),
		Params: mustJSON(t, map[string]any{"instance_id": cardID(1), "from_zone": "hand", "x_value": x}),
		Cost:   &legal.MoveCost{Mana: fmt.Sprintf("{%d}{U}{U}", x)},
	}
}

func TestWanShiTongIsPricedByItsX(t *testing.T) {
	for _, declared := range []bool{true, false} {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(wanShiTong(declared))), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(islands(10)...), withTurn(9, 0, "precombat_main"))
		v.Turn.PriorityHolder = 0
		in := input(0, v, passMove(0), castWanShiTong(t, 2), castWanShiTong(t, 8))
		small := rankValue(t, heuristic.New(), in, in.Moves[1].Label)
		big := rankValue(t, heuristic.New(), in, in.Moves[2].Label)
		t.Logf("declared %v: X=2 %.2f, X=8 %.2f", declared, small, big)
		if declared && big <= small {
			t.Errorf("declared: X=8 is priced %.2f, not above X=2's %.2f", big, small)
		}
		if !declared && big != small {
			t.Errorf("undeclared: X=8 %.2f and X=2 %.2f differ; the test no longer shows #8004", big, small)
		}
	}
}
