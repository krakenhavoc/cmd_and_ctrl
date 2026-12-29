package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_far_behind_test.go pins #7943's Config.SpreadFarBehindRaces
// (pile4): when planRace weighs two-turn races across seats at a
// four-seat table, of two as fast, as cheap and as sturdy, the one at a
// seat nearer the lead goes first, before the sure damage decides. The
// only race is still sent. The three-seat guards are race_sturdy_test.go
// and race_best_seat_test.go, which keep the sure damage first there.

// farBehindRaceBoard: my three 3/3s. Seat 1 has nothing at all and 14 life (far
// behind the table); seat 2 holds six lands, a tapped Wurm and a 1/1
// Elf on 9 life; seat 3 holds six lands and a 1/1 on 40. Both seat 1
// and seat 2 die to two swings.
func farBehindRaceBoard(t *testing.T, withSeat2 bool) (protocol.GameView, []legal.Move) {
	t.Helper()
	seats := []protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(14)), newSeat(2, withLife(9)), newSeat(3, withLife(40))}
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Bear A", 3, 3),
		creature(cardID(2), 0, "Bear B", 3, 3),
		creature(cardID(3), 0, "Bear C", 3, 3),
		creature(cardID(20), 2, "Elf", 1, 1),
		creature(cardID(21), 2, "Wurm", 5, 5, tapped()),
		creature(cardID(30), 3, "Elf", 1, 1),
	}
	for i := 0; i < 6; i++ {
		cards = append(cards, land(cardID(40+i), 2), land(cardID(50+i), 3))
	}
	if !withSeat2 {
		seats[2].Life = 40
	}
	v := newView(seats, withBattlefield(cards...), withTurn(13, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0)}
	for _, a := range []int{1, 2, 3} {
		for _, d := range []int{1, 2, 3} {
			moves = append(moves, attackMove(t, 0, cardID(a), d))
		}
	}
	return v, moves
}

// Two as-fast races: with the switch the race goes at seat 2, nearer the
// lead; without it, at the seat far behind, whose race the sure damage
// prefers.
func TestSpreadFarBehindRaceGoesNearerTheLead(t *testing.T) {
	v, moves := farBehindRaceBoard(t, true)
	in := input(0, v, moves...)
	off := decideWith(t, in, func(c *heuristic.Config) { c.SpreadFarBehindRaces = false })
	if got := chose(t, in, off); !strings.Contains(got, "Seat1") || !strings.Contains(off.Reason, "race") {
		t.Fatalf("switch off: decided %q (%s); want the race at the seat far behind", got, off.Reason)
	}
	on := decideWith(t, in, nil)
	if got := chose(t, in, on); !strings.Contains(got, "Seat2") || !strings.Contains(on.Reason, "race") {
		t.Fatalf("decided %q (%s); want the race at seat 2", got, on.Reason)
	}
}

// The only race is at the seat far behind: it is sent with the switch
// as without it.
func TestSpreadFarBehindRaceKeepsTheOnlyRace(t *testing.T) {
	v, moves := farBehindRaceBoard(t, false)
	in := input(0, v, moves...)
	on := decideWith(t, in, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.SpreadFarBehindRaces = false })
	if a, b := chose(t, in, on), chose(t, in, off); a != b || !strings.Contains(a, "Seat1") || !strings.Contains(on.Reason, "race") {
		t.Fatalf("decided %q (%s) with the switch and %q (%s) without; want the same race at seat 1", a, on.Reason, b, off.Reason)
	}
}
