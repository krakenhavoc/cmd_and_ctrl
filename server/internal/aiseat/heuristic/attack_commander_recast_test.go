package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_commander_recast_test.go pins Config.AttackChargesCommanderRecast
// (#8815, combat.go commanderDeath): a commander that dies attacking
// costs one CommanderTax for this death and one for each cast already
// made.

// A 4/4 commander against a seat whose one untapped creature, a 6/2,
// trades with it. On its first cast the trade is worth it and it goes;
// cast three times, the recast costs {8} more and it stays home. Off,
// it goes at any tax.
func TestMyCommanderCastThreeTimesDoesNotTradeIntoABlocker(t *testing.T) {
	run := func(casts int, on bool) (bool, string) {
		cmd := creature(cardID(999), 0, "Mirko, Obsessive Theorist", 4, 4, commander())
		cmd.ManaCost = "{2}{U}{B}"
		blk := creature(cardID(20), 1, "Ogre Brute", 6, 2)
		blk.ManaCost = "{3}"
		v := newView([]protocol.PlayerView{newSeat(0, withCommanderCasts(casts)), newSeat(1), newSeat(2)},
			withBattlefield(cmd, blk), withTurn(12, 0, "declare_attackers"))
		in := input(0, v, passMove(0), attackMove(t, 0, cardID(999), 1))
		return attacksIn(t, withConfig(func(c *heuristic.Config) { c.AttackChargesCommanderRecast = on }), in)
	}
	if ok, got := run(0, true); !ok {
		t.Errorf("first cast: want the trade attack, got %s", got)
	}
	if ok, got := run(3, true); ok {
		t.Errorf("cast three times: want it home, got %s", got)
	}
	if ok, got := run(3, false); !ok {
		t.Errorf("switch off: want the old attack at any tax, got %s", got)
	}
}
