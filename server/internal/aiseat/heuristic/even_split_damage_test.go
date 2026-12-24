package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7960: Fireball's X divided evenly among its targets. bot69's audit
// (seed 6969105 T8) had X=2 at seven targets, 0 damage each, at +24.41
// over X=8 at Moraug, which kills it. Declared, the X=8 at the 6/6 is
// taken and a split into more targets than X is declined; with
// Config.PriceEvenSplitDamage off the split is priced as before.
func TestFireballSharesItsXAmongItsTargets(t *testing.T) {
	id := cardID(1)
	fb := sorcery(id, 0, "Fireball", "{X}{R}", targetEntries(protocol.TargetPurposeView{Slot: 0, DamageIsX: true, DamageDividedEvenly: true}))
	moraug := creature(cardID(2), 1, "Moraug, Fury of Akoum", 6, 6)
	bird := creature(cardID(3), 2, "Ornithopter of Paradise", 0, 2)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(fb)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(9, 0, 100), moraug, bird)...), withTurn(8, 0, "precombat_main"))
	cast := func(x int, label string, targets ...map[string]string) legal.Move {
		return legal.Move{
			Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
			Label: fmt.Sprintf("Cast Fireball for X=%d %s", x, label), Source: uuid.MustParse(id),
			Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x, "targets": targets}),
		}
	}
	single := cast(8, "at Moraug", cardTarget(cardID(2)))
	wide := cast(2, "at three players, Moraug and the bird", playerTarget(1), playerTarget(2), playerTarget(3), cardTarget(cardID(2)), cardTarget(cardID(3)))
	none := cast(2, "with no target")
	in := input(0, v, passMove(0), single, wide, none)
	pol := heuristic.New()
	s, w := rankValue(t, pol, in, single.Label), rankValue(t, pol, in, wide.Label)
	t.Logf("X=8 at Moraug %.2f, X=2 at five targets %.2f", s, w)
	if d := decide(t, pol, in); d.Index != 1 {
		t.Errorf("chose %q (%s), want X=8 at Moraug", in.Moves[d.Index].Label, d.Reason)
	}
	if w > 0 {
		t.Errorf("X=2 at five targets deals nothing, priced %.2f", w)
	}
	if n := rankValue(t, pol, in, none.Label); n > 0 {
		t.Errorf("X=2 with no target deals nothing, priced %.2f", n)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceEvenSplitDamage = false })
	if ow := rankValue(t, off, in, wide.Label); ow <= 0 {
		t.Errorf("switch off: the split priced %.2f, want today's positive undeclared price", ow)
	}
}
