package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_trigger_kill_test.go pins Config.CastTriggersKillPick (#10390): a
// burn spell is not aimed at a seat its own cast triggers kill first.

func noCastTriggerKill() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CastTriggersKillPick = false
	return heuristic.NewWithConfig(cfg)
}

// guttersnipeTable is seed 19510901's seq 2286 cut down: the bot on 13
// with Veyran, Guttersnipe (2 to each opponent per instant or sorcery)
// and Firebrand Archer (1 per noncreature spell), so one instant deals 6
// to each opponent before it resolves; Seat1 on 19, Seat2 on `low`.
func guttersnipeTable(t *testing.T, low int) (protocol.GameView, []legal.Move) {
	t.Helper()
	veyran := creature(cardID(30), 0, "Veyran, Voice of Duality", 2, 2)
	veyran.Purpose = &protocol.PurposeView{InstantSorceryExtraTriggers: 1}
	snipe := castPayer(cardID(31), "Guttersnipe", "instant_or_sorcery", 2)
	archer := castPayer(cardID(32), "Firebrand Archer", "noncreature", 1)
	strike := lightningStrike(cardID(3))
	strike.TypeLine = "Instant"
	board := append(mountains(4, 40), veyran, snipe, archer)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(strike), withLife(13)), newSeat(1, withLife(19)), newSeat(2, withLife(low))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(3), "Cast Lightning Strike targeting Seat2", playerTarget(2)),
		castMove(t, 0, cardID(3), "Cast Lightning Strike targeting Seat1", playerTarget(1)),
	}
	return v, moves
}

func TestBurnSkipsTheSeatItsOwnCastTriggersKill(t *testing.T) {
	v, moves := guttersnipeTable(t, 2)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "its cast triggers kill a seat") {
		t.Fatalf("chose %q (%s), want Lightning Strike at the seat on 19: the six triggers kill the seat on 2 first", moves[i].Label, why)
	}
	// Off, the strike goes at the seat on 2, as in the game.
	if i, why := decideOn(t, noCastTriggerKill(), v, moves...); i != 1 {
		t.Errorf("switch off chose %q (%s), want the seat on 2", moves[i].Label, why)
	}
}

// A seat the triggers leave alive is still the burn's kill: on 8 the six
// triggers leave 2, and the Strike's 3 finishes it.
func TestBurnStillFinishesASeatTheTriggersLeaveAlive(t *testing.T) {
	v, moves := guttersnipeTable(t, 8)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 {
		t.Fatalf("chose %q (%s), want Lightning Strike at the seat on 8", moves[i].Label, why)
	}
	if strings.Contains(why, "#10390") {
		t.Errorf("reason %q: the triggers do not kill this seat", why)
	}
}
