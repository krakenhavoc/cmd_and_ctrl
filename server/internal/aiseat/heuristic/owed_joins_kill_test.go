package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// owed_joins_kill_test.go pins Config.OwedJoinsKill (#7176): a
// Goblin that Goblin Rabblemaster forces into combat joins the killing
// swing the bot has already declared, rather than going at the seat its
// ordinary attack price prefers.

// owedKillBoard is M1 151012 B turn 7 cut down: two 3/3s already attack
// seat 1, on `life` with one untapped 2/2. At 3 life the kill is made
// whatever the 2/2 blocks, so the all-in leaves the Goblin out of it and
// the requirement sends it alone. Seat 2's 0/4 Wall blocks it for
// nothing, which the attack price reads as the cheaper seat.
func owedKillBoard(t *testing.T, life int) protocol.GameView {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Goblin", 1, 1),
		creature(cardID(2), 0, "Hellrider", 3, 3, attacking(1)),
		creature(cardID(3), 0, "Guttersnipe", 3, 3, attacking(1)),
		creature(cardID(900), 1, "Thopter", 2, 2),
		creature(cardID(901), 2, "Wall", 0, 4),
	}
	s1 := newSeat(1)
	s1.Life = life
	return newView([]protocol.PlayerView{newSeat(0), s1, newSeat(2)},
		withBattlefield(cards...), withTurn(7, 0, "declare_attackers"))
}

func owedMoves(t *testing.T) []legal.Move {
	t.Helper()
	moves := []legal.Move{attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(1), 2)}
	for i := range moves {
		moves[i].AlwaysLegal = true
	}
	return moves
}

func TestOwedAttackJoinsTheKill(t *testing.T) {
	in := input(0, owedKillBoard(t, 3), owedMoves(t)...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") {
		t.Fatalf("decided %q (%s); want the owed Goblin in the swing that kills seat 1", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.OwedJoinsKill = false })
	if got := chose(t, in, off); !strings.Contains(got, "Seat2") {
		t.Fatalf("knob off: decided %q (%s); want the priced seat, as before", got, off.Reason)
	}
}

// TestOwedAttackWithNoKillKeepsItsPrice: at 20 life the swing at seat 1
// kills nothing, so the Goblin goes where its price sends it, as before.
func TestOwedAttackWithNoKillKeepsItsPrice(t *testing.T) {
	in := input(0, owedKillBoard(t, 20), owedMoves(t)...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") {
		t.Fatalf("decided %q (%s); want the priced seat when no kill is under way", got, d.Reason)
	}
}

// TestOwedAttackNeedsADeclaredSwing: the bot kept its creatures home,
// so nothing of its attacks seat 1 and the Goblin is not sent alone
// at seat 1 however the board could have killed.
func TestOwedAttackNeedsADeclaredSwing(t *testing.T) {
	v := owedKillBoard(t, 3)
	for i := range v.Battlefield.Cards {
		v.Battlefield.Cards[i].AttackingTarget = ""
	}
	in := input(0, v, owedMoves(t)...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") {
		t.Fatalf("decided %q (%s); want the priced seat with no swing declared", got, d.Reason)
	}
}
