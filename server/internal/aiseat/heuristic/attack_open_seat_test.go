package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_open_seat_test.go pins #6609 (Config.AttackOpenSeats): an
// attacker with a seat that cannot block it goes at that seat, not into
// one that blocks for free.

// openSeatBoard is judged-9f13d674-400-s2 cut down: my 3/1 into seat 1's
// untapped 4/3 commander, while seats 2 and 3 have no creature at all.
// Seat 1 is the threat leader (more cards, a bigger board), so the
// threat scale and the focus used to point the attack at it.
func openSeatBoard(t *testing.T, opts ...func(*protocol.CardView)) (protocol.GameView, []legal.Move) {
	t.Helper()
	goreclaw := creature(cardID(900), 1, "Goreclaw", 4, 3)
	goreclaw.IsCommander = true
	for _, o := range opts {
		o(&goreclaw)
	}
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Cathar Commando", 3, 1),
		goreclaw,
		creature(cardID(901), 1, "Bristling Hydra", 4, 3, tapped()),
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(11, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(1), 3),
	}
}

func TestAttackGoesAtAnOpenSeat(t *testing.T) {
	v, moves := openSeatBoard(t)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") && !strings.Contains(got, "Seat3") {
		t.Fatalf("decided %q (%s); want the attack at an open seat", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackOpenSeats = false })
	if got := chose(t, in, off); !strings.Contains(got, "Seat1") {
		t.Fatalf("knob off: decided %q (%s); want the old attack into the blocker", got, off.Reason)
	}
}

// TestAttackIntoABlockerItCanEvade: a flier is not blocked by Goreclaw,
// so every seat is open and the threat leader takes it as before.
func TestAttackIntoABlockerItCanEvade(t *testing.T) {
	v, moves := openSeatBoard(t)
	v.Battlefield.Cards[0].Abilities = []string{"flying"}
	in := input(0, v, moves...)
	on := chose(t, in, decideWith(t, in, nil))
	off := chose(t, in, decideWith(t, in, func(c *heuristic.Config) { c.AttackOpenSeats = false }))
	if on != off {
		t.Fatalf("a flier: decided %q with the knob and %q without; want the same", on, off)
	}
}

// TestAttackStillGoesForTheKill: a blocked seat the swing kills is
// still attacked.
func TestAttackStillGoesForTheKill(t *testing.T) {
	v, moves := openSeatBoard(t)
	v.Seats[1].Life = 2
	// Two more attackers: the defender blocks one of three, and 3 + 3
	// connect into its 2 life.
	v.Battlefield.Cards = append(v.Battlefield.Cards,
		creature(cardID(2), 0, "Bear", 3, 3), creature(cardID(3), 0, "Bear", 3, 3))
	moves = append(moves, attackMove(t, 0, cardID(2), 1), attackMove(t, 0, cardID(3), 1))
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") {
		t.Fatalf("decided %q (%s); want the all-in at the seat on 2", got, d.Reason)
	}
}

// TestOwedAttackGoesAtAnOpenSeat is judged-4da4b9e3-1469-s2: a Goblin a
// requirement forces into combat, with no pass on offer, goes at a seat
// that cannot block it rather than the first one listed.
func TestOwedAttackGoesAtAnOpenSeat(t *testing.T) {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Goblin", 1, 1),
		creature(cardID(900), 1, "Y'shtola", 2, 4),
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(11, 0, "declare_attackers"))
	moves := []legal.Move{attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(1), 2)}
	for i := range moves {
		moves[i].AlwaysLegal = true
	}
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") {
		t.Fatalf("decided %q (%s); want the owed attack at the open seat", got, d.Reason)
	}
	// #6795's free damage at an open seat is the other road there.
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackOpenSeats, c.AttackOpenFree = false, false })
	if got := chose(t, in, off); !strings.Contains(got, "Seat1") {
		t.Fatalf("knobs off: decided %q (%s); want the first owed move", got, off.Reason)
	}
}
