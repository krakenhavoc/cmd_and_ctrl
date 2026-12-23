package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_kill_yield_test.go pins #7141's Config.BlockKillsYield: the
// attacker a block kills is worth what its engine rows would keep
// yielding its controller.

func sentinelAttacker() protocol.CardView {
	s := creature(cardID(900), 1, "Esper Sentinel", 1, 1)
	s.ManaCost = "{W}"
	s.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw unless caster pays {X}",
		Purpose: &protocol.PurposeView{Draws: 1, Fires: "opponent_cast"}}}
	s.Tapped = true
	s.AttackingTarget = seatID(0).String()
	return s
}

func blocksSentinel(t *testing.T, tweak func(*heuristic.Config)) (bool, string) {
	t.Helper()
	sentinel := sentinelAttacker()
	witness := creature(cardID(1), 0, "Eternal Witness", 2, 1)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(sentinel, witness), withTurn(6, 1, "declare_blockers"))
	in := input(0, v, blockMove(t, 0, witness.InstanceID, sentinel.InstanceID), finishBlocksMove(0))
	d := decideWith(t, in, tweak)
	return strings.HasPrefix(chose(t, in, d), "Block"), d.Reason
}

// judged-6c71faf3-969-s2 cut down: a 2/1 trades with the attacking
// Esper Sentinel at 30 life. Off, it takes the 1.
func TestABlockTradesWithATaxEngine(t *testing.T) {
	if got, why := blocksSentinel(t, nil); !got {
		t.Errorf("no block of Esper Sentinel (%s); want the trade", why)
	}
	if got, _ := blocksSentinel(t, func(c *heuristic.Config) { c.BlockKillsYield = false }); got {
		t.Errorf("with BlockKillsYield off the 2/1 blocked too; the test shows nothing")
	}
}
