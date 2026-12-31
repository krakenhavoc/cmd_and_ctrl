package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// star_target_order_test.go is data200's #10426 (star_target_order.go):
// with Config.StarAllyRemoval, a Star ally of convenience's permanent
// reaches the enumerator's cap after an enemy's comparable one.

// starOrderBoard is seed 20031000's turn-5 shape: the bot on seat 0
// (enemies 2 and 3) faces its ally's (seat 1) 3/3 Thopter, bigger than
// its enemy's (seat 2) 2/2 Veyran, and has a 2/2 of its own.
func starOrderBoard(seats []protocol.PlayerView) (protocol.GameView, [3]string) {
	ally := creature(cardID(1), 1, "Thopter", 3, 3, keywords("flying"))
	enemy := creature(cardID(2), 2, "Veyran, Voice of Duality", 2, 2)
	mine := creature(cardID(3), 0, "Bear", 2, 2)
	v := newView(seats, withBattlefield(ally, enemy, mine), withTurn(5, 0, "precombat_main"))
	return v, [3]string{ally.InstanceID, enemy.InstanceID, mine.InstanceID}
}

func starOrderOf(t *testing.T, on bool, seats []protocol.PlayerView) (ally, enemy, mine float64) {
	t.Helper()
	c := heuristic.DefaultConfig()
	c.StarAllyRemoval = on
	v, ids := starOrderBoard(seats)
	order := orderOf(t, heuristic.NewWithConfig(c), v, 0)
	at := func(id string) float64 { return order(legal.TargetCandidate{ID: mustUUID(t, id)}) }
	return at(ids[0]), at(ids[1]), at(ids[2])
}

// The enemy's 2/2 is ordered ahead of the ally's bigger Thopter. With
// the switch off the Thopter came first, as it did in the game.
func TestStarTargetOrderPutsAnEnemyAheadOfAnAlly(t *testing.T) {
	if ally, enemy, _ := starOrderOf(t, false, starSeats()); ally <= enemy {
		t.Fatalf("with StarAllyRemoval off the ally's Thopter is %.2f and the enemy's Veyran %.2f: the test shows nothing", ally, enemy)
	}
	if ally, enemy, _ := starOrderOf(t, true, starSeats()); ally >= enemy {
		t.Errorf("the ally's Thopter is %.2f and the enemy's Veyran %.2f: want the enemy's first", ally, enemy)
	}
}

// The bot's own permanent, an enemy's and a racing ally's keep their
// places, and away from a Star table nothing changes.
func TestStarTargetOrderLeavesEveryOtherSeatAlone(t *testing.T) {
	onA, onE, onM := starOrderOf(t, true, starSeats())
	offA, offE, offM := starOrderOf(t, false, starSeats())
	if onE != offE || onM != offM {
		t.Errorf("enemy %.2f/%.2f, own %.2f/%.2f with the switch on/off: want the same", onE, offE, onM, offM)
	}
	if onA >= offA {
		t.Errorf("the ally's Thopter is %.2f on and %.2f off: want it lower on", onA, offA)
	}

	racing := starSeats()
	racing[3].Eliminated = true // seat 1's enemy on seat 3 is out
	if on, _, _ := starOrderOf(t, true, racing); on != offA {
		t.Errorf("a racing ally's Thopter is %.2f, %.2f without the switch: want the same", on, offA)
	}

	ffa := starSeats()
	for i := range ffa {
		ffa[i].StarEnemies = nil
	}
	onF, _, _ := starOrderOf(t, true, ffa)
	offF, _, _ := starOrderOf(t, false, ffa)
	if onF != offF {
		t.Errorf("at a free-for-all the Thopter is %.2f with the switch, %.2f without: want the same", onF, offF)
	}
}
