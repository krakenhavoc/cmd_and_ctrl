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
	on := chose(t, in, decideWith(t, in, nil))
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
	on := chose(t, in, decideWith(t, in, nil))
	off := chose(t, in, decideWith(t, in, func(c *heuristic.Config) { c.SpreadAttacks = false }))
	if on != off {
		t.Fatalf("another seat's round: decided %q with the knob and %q without; want the same", on, off)
	}
}
