package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cant_block_attacker_test.go is Config.CantBlockNeedsAttacker
// (cant_block_idle.go, #9336's audit): a bare "can't block this turn" is
// worth nothing unless the bot has an attacker the pick could block.

func cantBlockSorcery() protocol.CardView {
	c := spell(cardID(1), 0, "Panic Spell", "{1}{R}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, UntilEndOfTurn: "harm", Pump: &protocol.PumpView{CantBlock: true}}}}
	return c
}

func cantBlockWindow(t *testing.T, active int, step string, mine ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	sp, giant := cantBlockSorcery(), creature(cardID(23), 1, "Hill Giant", 5, 5)
	m := castMove(t, 0, sp.InstanceID, "Panic Spell on Hill Giant")
	m.Params = mustJSON(t, map[string]any{"instance_id": sp.InstanceID, "from_zone": "hand", "targets": []map[string]string{cardTarget(giant.InstanceID)}})
	bf := append(manaLands(2, 0, 90), mine...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(sp)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(bf, giant)...), withTurn(9, active, step))
	return v, []legal.Move{passMove(0), m}
}

func TestCantBlockNeedsAnAttackerItBlocks(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.CantBlockNeedsAttacker = false })
	wurm := creature(cardID(40), 0, "Craw Wurm", 6, 4)
	drake := creature(cardID(41), 0, "Wind Drake", 2, 2, keywords("flying"))
	for _, tc := range []struct {
		name   string
		active int
		step   string
		mine   []protocol.CardView
	}{
		{"no creature of the bot's", 0, "precombat_main", nil},
		{"only a flier the Giant can't block", 0, "precombat_main", []protocol.CardView{drake}},
		{"another player's turn", 1, "beginning_of_combat", []protocol.CardView{wurm}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, moves := cantBlockWindow(t, tc.active, tc.step, tc.mine...)
			if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
				t.Errorf("cast it (%s); the Giant's blocks stop nothing the bot does", why)
			}
			if i, why := decideOn(t, off, v, moves...); i != 1 {
				t.Errorf("switch off: passed (%s); the test shows nothing", why)
			}
		})
	}
	// The bot's Wurm, which the Giant would block, still wants it gone.
	v, moves := cantBlockWindow(t, 0, "precombat_main", wurm)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("passed (%s) with an attacker the Giant blocks", why)
	}
}
