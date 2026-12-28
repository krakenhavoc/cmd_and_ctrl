package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// star_test.go pins Config.StarAware (ADR 0252 §6, #8524, star.go): at a
// Star table the bot's enemies are the two players not beside it, fixed
// by the seats, and its allies count for less.

func starPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.StarAware = on
	return heuristic.NewWithConfig(c)
}

// starSeats is a Star table: seat s's enemies are s+2 and s+3 (mod 5).
func starSeats() []protocol.PlayerView {
	var seats []protocol.PlayerView
	for i := range 5 {
		s := newSeat(i)
		s.StarEnemies = []string{seatID((i + 2) % 5).String(), seatID((i + 3) % 5).String()}
		s.Hand.Count = 4
		seats = append(seats, s)
	}
	return seats
}

// starAttackBoard: the bot on seat 0 has a 3/3. Its ally on seat 1 has
// the table's biggest board, all tapped, so it leads the free-for-all
// threat ranking; its enemy on seat 2 has a smaller one.
func starAttackBoard() []protocol.CardView {
	bear := creature(cardID(1), 0, "Bear", 3, 3)
	var board []protocol.CardView
	board = append(board, bear)
	for k, p := range []int{6, 6, 5} {
		c := creature(cardID(10+k), 1, "Ally Brute", p, p)
		c.Tapped = true
		board = append(board, c)
	}
	e := creature(cardID(20), 2, "Enemy Cub", 2, 2)
	e.Tapped = true
	board = append(board, e)
	return board
}

func starAttackInput(t *testing.T, seats []protocol.PlayerView) (string, []legal.Move) {
	t.Helper()
	moves := []legal.Move{passMove(0)}
	for s := 1; s < 5; s++ {
		moves = append(moves, attackMove(t, 0, cardID(1), s))
	}
	v := newView(seats, withBattlefield(starAttackBoard()...), withTurn(9, 0, "declare_attackers"))
	in := input(0, v, moves...)
	dOn := decide(t, starPolicy(true), in)
	t.Logf("on: %s", dOn.Reason)
	on := chose(t, in, dOn)
	off := chose(t, in, decide(t, starPolicy(false), in))
	return on + "|" + off, moves
}

// ADR 0252 §6: the bot attacks an enemy, not the ally who leads the
// table. Without the switch it goes for the leader.
func TestStarBotAttacksAnEnemyNotTheLeadingAlly(t *testing.T) {
	got, _ := starAttackInput(t, starSeats())
	on, off, _ := strings.Cut(got, "|")
	if !strings.Contains(on, "Seat2") && !strings.Contains(on, "Seat3") {
		t.Errorf("StarAware chose %q, want an attack at an enemy (seat 2 or 3)", on)
	}
	if !strings.Contains(off, "Seat1") {
		t.Errorf("switch off chose %q, want the leading ally; the test no longer shows the difference", off)
	}
}

// ADR 0252 §6: enemies weigh StarEnemyWeight and allies StarAllyWeight
// in ScoreEval; an ally whose own first enemy is out weighs
// StarRacingAllyWeight.
func TestStarWeights(t *testing.T) {
	w := heuristic.DefaultWeights()
	evals := func(foe *heuristic.SeatEval) map[string]*heuristic.SeatEval {
		return map[string]*heuristic.SeatEval{"me": {ID: "me", Strength: 10}, "foe": foe}
	}
	plain := w.ScoreEval(evals(&heuristic.SeatEval{ID: "foe", Strength: 10}), "me")
	enemy := w.ScoreEval(evals(&heuristic.SeatEval{ID: "foe", Strength: 10, StarWeight: heuristic.StarEnemyWeight}), "me")
	ally := w.ScoreEval(evals(&heuristic.SeatEval{ID: "foe", Strength: 10, StarWeight: heuristic.StarAllyWeight}), "me")
	if !(enemy < plain && plain < ally) {
		t.Errorf("scores enemy %.2f, plain %.2f, ally %.2f: want an enemy's strength to weigh most and an ally's least", enemy, plain, ally)
	}
	if !(heuristic.StarAllyWeight < heuristic.StarRacingAllyWeight && heuristic.StarRacingAllyWeight < heuristic.StarEnemyWeight) {
		t.Error("a racing ally should weigh between an ally and an enemy")
	}
}

// ADR 0252 §6: once the ally on seat 1 has one of its own enemies (3,
// 4) out, it is a departure from winning; with its board the bot turns
// on it. Seat 3 is out, so the bot's remaining enemy is seat 2.
func TestStarBotChecksARacingAlly(t *testing.T) {
	seats := starSeats()
	seats[3].Eliminated = true
	got, _ := starAttackInput(t, seats)
	on, _, _ := strings.Cut(got, "|")
	if !strings.Contains(on, "Seat1") {
		t.Errorf("StarAware chose %q, want the racing ally on seat 1 (its board outweighs the enemy's at 1.5 against 2)", on)
	}
}
