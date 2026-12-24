package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7959: Blue Sun's Zenith ("Target player draws X cards") declared no
// target purpose, so the bot cast it at an opponent: 10 of 10 casts in
// bot69's audit games, its own seat the lowest-priced target. Declared
// DrawsIsX, the X=4 draw at the bot beats the same draw at either
// opponent; with Config.PriceTargetDrawsX off it does not.
func TestBlueSunsZenithDrawsTheBotItsX(t *testing.T) {
	id := cardID(1)
	bsz := spell(id, 0, "Blue Sun's Zenith", "{X}{U}{U}{U}")
	bsz.Purpose = targetEntries(protocol.TargetPurposeView{Slot: 0, DrawsIsX: true})
	bsz.Purpose.Answers = &[]string{"value"}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bsz)), newSeat(1), newSeat(2)},
		withBattlefield(manaLands(7, 0, 100)...), withTurn(7, 0, "precombat_main"))
	at := func(seat int) legal.Move {
		return legal.Move{
			Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
			Label: fmt.Sprintf("Cast Blue Sun's Zenith for X=4 targeting seat %d", seat), Source: uuid.MustParse(id),
			Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": 4,
				"targets": []map[string]string{playerTarget(seat)}}),
		}
	}
	in := input(0, v, passMove(0), at(0), at(1), at(2))
	pol := heuristic.New()
	me, them, other := rankValue(t, pol, in, in.Moves[1].Label), rankValue(t, pol, in, in.Moves[2].Label), rankValue(t, pol, in, in.Moves[3].Label)
	t.Logf("at the bot %.2f, at seat 1 %.2f, at seat 2 %.2f", me, them, other)
	if me <= them || me <= other {
		t.Errorf("X=4 at the bot %.2f is no better than at an opponent (%.2f, %.2f)", me, them, other)
	}
	if d := decide(t, pol, in); d.Index != 1 {
		t.Errorf("chose %q (%s), want the draw at the bot", in.Moves[d.Index].Label, d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceTargetDrawsX = false })
	if d := decide(t, off, in); d.Index == 1 {
		t.Errorf("switch off: chose the draw at the bot (%s), want today's opponent pick", d.Reason)
	}
}
