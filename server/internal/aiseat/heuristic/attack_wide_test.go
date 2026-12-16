package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_wide_test.go pins Config.AttackWide (#6640): eight 1/1
// tokens against the leading seat, on 20 life with one untapped 2/4. Each token alone dies to
// the block, so the creature-at-a-time price sends none; together seven
// connect.
func wideBoard(t *testing.T, tokens int) (protocol.GameView, []legal.Move) {
	t.Helper()
	var cards []protocol.CardView
	var moves []legal.Move
	moves = append(moves, passMove(0))
	for i := 0; i < tokens; i++ {
		id := cardID(1 + i)
		cards = append(cards, creature(id, 0, "Goblin", 1, 1, func(c *protocol.CardView) { c.IsToken = true }))
		moves = append(moves, attackMove(t, 0, id, 1))
	}
	cards = append(cards,
		creature(cardID(900), 1, "Icetill Explorer", 2, 4),
		creature(cardID(903), 1, "Wurm", 6, 6, tapped()),
		creature(cardID(901), 2, "Bear", 2, 2, tapped()),
		creature(cardID(902), 3, "Bear", 2, 2, tapped()))
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	seats[0].Life = 30
	seats[1].Life = 20
	v := newView(seats, withBattlefield(cards...), withTurn(20, 0, "declare_attackers"))
	return v, moves
}

func TestAWideSwingGoesWhereNoOneTokenWould(t *testing.T) {
	v, moves := wideBoard(t, 8)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") || !strings.Contains(d.Reason, "swing of") {
		t.Fatalf("decided %q (%s); want the wide swing at seat 1", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackWide = false })
	if got := chose(t, in, off); got != "Pass priority" {
		t.Fatalf("knob off: decided %q (%s); want no attack", got, off.Reason)
	}
}

// Two tokens into one blocker that kills: one connects, one dies, and
// one point is not worth a token.
func TestANarrowSwingStaysHome(t *testing.T) {
	v, moves := wideBoard(t, 2)
	in := input(0, v, moves...)
	if d := decideWith(t, in, nil); chose(t, in, d) != "Pass priority" {
		t.Fatalf("decided %q (%s); want no attack", chose(t, in, d), d.Reason)
	}
}

// A swing under way is finished: with three tokens declared, the rest
// follow at the same seat.
func TestAWideSwingIsFinished(t *testing.T) {
	v, moves := wideBoard(t, 8)
	for i := 0; i < 3; i++ {
		v.Battlefield.Cards[i].AttackingTarget = seatID(1).String()
		v.Battlefield.Cards[i].Tapped = true
	}
	moves = append(moves[:1], moves[4:]...)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") {
		t.Fatalf("decided %q (%s); want the swing finished at seat 1", got, d.Reason)
	}
}
