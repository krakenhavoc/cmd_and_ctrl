package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_spread_test.go pins #7943 (Config.SpreadAttacks): a seat the
// other seats already hit hard this round draws less of the bot's
// damage, unless the damage kills it.

// spreadBoard is a dogpile in progress: no seat has a creature, and seat
// 2 has lost 12 life since its last turn (28 left) while seats 1 and 3
// lost nothing. My 3/3 may attack any of them.
func spreadBoard(t *testing.T) (protocol.GameView, []legal.Move) {
	t.Helper()
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	seats[2].Life = 28
	seats[2].LifeLostSinceTurnOf = map[string]int{seats[0].ID: 12}
	v := newView(seats, withBattlefield(creature(cardID(1), 0, "Bear", 3, 3)), withTurn(11, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(1), 3),
	}
}

func TestSpreadAttackGoesPastASeatHitHardThisRound(t *testing.T) {
	v, moves := spreadBoard(t)
	in := input(0, v, moves...)
	off := decideWith(t, in, func(c *heuristic.Config) { c.SpreadAttacks = false })
	if got := chose(t, in, off); !strings.Contains(got, "Seat2") {
		t.Fatalf("knob off: decided %q (%s); want the attack at the seat on 28", got, off.Reason)
	}
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Seat2") || !strings.Contains(got, "Attack") {
		t.Fatalf("decided %q (%s); want the attack at a seat not hit this round", got, d.Reason)
	}
}

// A seat the attack kills is attacked however hard it was hit.
func TestSpreadAttackStillTakesTheKill(t *testing.T) {
	v, moves := spreadBoard(t)
	v.Seats[2].Life = 3
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") {
		t.Fatalf("decided %q (%s); want the kill at the seat on 3", got, d.Reason)
	}
}

// With every opponent hit alike there is no excess, and nothing moves.
func TestSpreadAttackLeavesAnEvenRoundAlone(t *testing.T) {
	v, moves := spreadBoard(t)
	for i := 1; i < 4; i++ {
		v.Seats[i].LifeLostSinceTurnOf = map[string]int{v.Seats[0].ID: 12}
	}
	in := input(0, v, moves...)
	on := chose(t, in, decideWith(t, in, roundOnly))
	off := chose(t, in, decideWith(t, in, func(c *heuristic.Config) { c.SpreadAttacks = false }))
	if on != off {
		t.Fatalf("an even round: decided %q with the knob and %q without; want the same", on, off)
	}
}

// The bot reads each seat over its own round, since its own last turn:
// life seat 2 lost since another seat's last turn moves nothing.
func TestSpreadAttackReadsTheBotsOwnRound(t *testing.T) {
	v, moves := spreadBoard(t)
	v.Seats[2].LifeLostSinceTurnOf = map[string]int{v.Seats[3].ID: 12}
	in := input(0, v, moves...)
	on := chose(t, in, decideWith(t, in, roundOnly))
	off := chose(t, in, decideWith(t, in, func(c *heuristic.Config) { c.SpreadAttacks = false }))
	if on != off {
		t.Fatalf("another seat's round: decided %q with the knob and %q without; want the same", on, off)
	}
}

// roundOnly reads this round alone: Config.SpreadCumulative off.
func roundOnly(c *heuristic.Config) { c.SpreadCumulative = false }

// wornBoard is spreadBoard over the game, not the round: seat 2 is on 22
// while seats 1 and 3 are on 40, and nobody lost life this round.
func wornBoard(t *testing.T) (protocol.GameView, []legal.Move) {
	t.Helper()
	v, moves := spreadBoard(t)
	v.Seats[2].Life = 22
	v.Seats[2].LifeLostSinceTurnOf = nil
	return v, moves
}

// Config.SpreadCumulative: a seat the table has worn down over earlier
// rounds draws less of the bot's damage, though this round was even.
func TestSpreadAttackGoesPastASeatWornDown(t *testing.T) {
	v, moves := wornBoard(t)
	in := input(0, v, moves...)
	off := decideWith(t, in, roundOnly)
	if got := chose(t, in, off); !strings.Contains(got, "Seat2") {
		t.Fatalf("round only: decided %q (%s); want the attack at the seat on 22", got, off.Reason)
	}
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Seat2") || !strings.Contains(got, "Attack") {
		t.Fatalf("decided %q (%s); want the attack at a seat on 40", got, d.Reason)
	}
}

// A worn-down seat the attack kills is still attacked.
func TestSpreadAttackWornDownStillTakesTheKill(t *testing.T) {
	v, moves := wornBoard(t)
	v.Seats[2].Life = 3
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") {
		t.Fatalf("decided %q (%s); want the kill at the seat on 3", got, d.Reason)
	}
}

// Every opponent alike behind is no one seat worn down: nothing moves.
func TestSpreadAttackLeavesAnEvenTableAlone(t *testing.T) {
	v, moves := wornBoard(t)
	for i := 1; i < 4; i++ {
		v.Seats[i].Life = 22
	}
	in := input(0, v, moves...)
	on := chose(t, in, decideWith(t, in, nil))
	off := chose(t, in, decideWith(t, in, roundOnly))
	if on != off {
		t.Fatalf("an even table: decided %q with the knob and %q without; want the same", on, off)
	}
}
