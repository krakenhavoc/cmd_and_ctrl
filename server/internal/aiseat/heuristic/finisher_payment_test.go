package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// finisher_payment_test.go — #7697 (Config.FinishersCountPayment): a
// team pump cast is priced once it is paid for.

func finishersFree() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.FinishersCountPayment = false
	return heuristic.NewWithConfig(cfg)
}

func paidOverrunTable(t *testing.T, oppLife int, mine, theirs []protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	overrun := overrunCard(cardID(1))
	board := append(append([]protocol.CardView(nil), mine...), theirs...)
	played := func(p *protocol.PlayerView) { p.LandsPlayedThisTurn = 1 }
	v := newView([]protocol.PlayerView{newSeat(0, withHand(overrun), played, withLife(20)), newSeat(1, withLife(oppLife))},
		withBattlefield(board...), withTurn(4, 0, "precombat_main"))
	return v, []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Overrun")}
}

// data59's seed 7820007, turn 4: four Forests and a lone Llanowar Elves,
// an opponent's Viashino Pyromancer untapped. The Elves pay the fifth
// mana, so nothing is left to attack with. Before #7697 it was "team
// pump +3/+3 attack" and the cast did nothing.
func TestOverrunDoesNotCountTheElvesThatPayForIt(t *testing.T) {
	mine := append(finisherForests(4, 40), manaDork(cardID(20), "Llanowar Elves", 1, 1, "{G}"))
	theirs := []protocol.CardView{
		creature(cardID(30), 1, "Viashino Pyromancer", 2, 1),
		creature(cardID(31), 1, "Courageous Goblin", 2, 2, tapped()),
		creature(cardID(32), 1, "Courageous Goblin", 2, 2, tapped()),
	}
	v, moves := paidOverrunTable(t, 20, mine, theirs)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("cast Overrun that taps its only attacker to pay: %s", why)
	}
	if i, why := decideOn(t, finishersFree(), v, moves...); i != 1 {
		t.Errorf("switch off: chose %d (%s); want Overrun, as before #7697", i, why)
	}
}

// data59's seed 7820000, turn 5: five Forests pay without a creature,
// but one Cackling Prowler into three untapped 2-power blockers gains no
// attack. Before #7697 the cast kept the 1.80 proxy and nothing attacked.
func TestOverrunThatAddsNoAttackStaysInHand(t *testing.T) {
	mine := append(finisherForests(5, 40), creature(cardID(20), 0, "Cackling Prowler", 4, 3))
	theirs := []protocol.CardView{
		creature(cardID(30), 1, "Courageous Goblin", 2, 2),
		creature(cardID(31), 1, "Courageous Goblin", 2, 2),
		creature(cardID(32), 1, "Viashino Pyromancer", 2, 1),
	}
	v, moves := paidOverrunTable(t, 18, mine, theirs)
	i, why := decideOn(t, finishersFree(), v, moves...)
	if i != 1 {
		t.Skipf("switch off no longer casts it (%s); the board does not reproduce the window", why)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("cast an Overrun that adds no attack: %s", why)
	}
}

// The kill still casts it: four Forests and Llanowar Elves pay, three
// Bears pumped to 5/5 tramplers are 15 at an opponent on 14 with no
// blocker, with the Elves tapped.
func TestOverrunStillKillsWithTheElvesTapped(t *testing.T) {
	mine := append(finisherForests(4, 40), manaDork(cardID(20), "Llanowar Elves", 1, 1, "{G}"))
	mine = append(mine, finisherBears(3, 10, 0)...)
	v, moves := paidOverrunTable(t, 14, mine, nil)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("chose %d (%s); want Overrun for the kill", i, why)
	}
}

// After combat the pump adds nothing, so the sorcery stays in hand. The
// first fix left the proxy there, and replaying data59's seeds moved ten
// Overruns to the postcombat main phase (7820207 turn 6 among them).
func TestOverrunAfterCombatStaysInHand(t *testing.T) {
	mine := append(finisherForests(5, 40), finisherBears(2, 10, 0)...)
	v, moves := paidOverrunTable(t, 13, mine, nil)
	v.Turn.Step = "postcombat_main"
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("cast Overrun after combat: %s", why)
	}
	if i, why := decideOn(t, finishersFree(), v, moves...); i != 1 {
		t.Skipf("switch off no longer casts it after combat (%s)", why)
	}
}
