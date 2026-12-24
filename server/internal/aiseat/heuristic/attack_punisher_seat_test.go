package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func noPunisherSeat() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PunisherKillsSeat = false
	return heuristic.NewWithConfig(cfg)
}

// #6610: seat 2's Aurelia deals 3 to each of its opponents at the fifth
// attacker, and seat 1 is on `life`. Four Humans attack seat 3, and a 6/6
// can go at seat 1 or seat 3.
func fifthAttacker(t *testing.T, myLife, life int) (protocol.GameView, []legal.Move) {
	t.Helper()
	board := []protocol.CardView{aurelia(cardID(30), 2)}
	for i := 0; i < 4; i++ {
		board = append(board, creature(cardID(10+i), 0, "Human", 1, 1, attacking(3), tapped()))
	}
	big := creature(cardID(20), 0, "Wurm", 6, 6)
	board = append(board, big, creature(cardID(40), 3, "Giant", 8, 8))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(myLife)), newSeat(1, withLife(life)), newSeat(2, withLife(43)), newSeat(3, withLife(20))},
		withBattlefield(board...), withTurn(7, 0, "declare_attackers"))
	return v, []legal.Move{passMove(0), attackMove(t, 0, big.InstanceID, 1), attackMove(t, 0, big.InstanceID, 3)}
}

func TestTheSeatAureliaKillsNeedsNoAttacker(t *testing.T) {
	v, moves := fifthAttacker(t, 30, 3)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Errorf("chose %d (%s), want the fifth attacker at seat 3: Aurelia's 3 kills seat 1", i, why)
	}
	if i, why := decideOn(t, noPunisherSeat(), v, moves...); i != 1 {
		t.Errorf("switch off: chose %d (%s), want the attack at the seat on 3, as before", i, why)
	}
	// On 4 life seat 1 outlives the trigger, so it needs the attacker.
	v, moves = fifthAttacker(t, 30, 4)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("seat 1 on 4: chose %d (%s), want it attacked", i, why)
	}
	// On 3 life the bot would die to the trigger as well.
	v, moves = fifthAttacker(t, 3, 3)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 2 {
		t.Errorf("the bot on 3: chose %d (%s), its own death", i, why)
	}
	// With no other seat to attack, the pick stands.
	v, moves = fifthAttacker(t, 30, 3)
	if i, why := decideOn(t, heuristic.New(), v, moves[:2]...); i != 1 {
		t.Errorf("one seat to attack: chose %d (%s), want it attacked", i, why)
	}
}
