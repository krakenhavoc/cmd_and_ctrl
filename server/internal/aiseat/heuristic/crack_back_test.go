package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_back_test.go pins #6608 (Config.AttackKeepsBlockers): an
// attacker is charged what it is worth on defence until the bot untaps.

// crackBoard is judged-703686f5-1213-s3 cut down: me on `life` with a
// 3/2 flier and a 1/1, seat 1 open (its creatures tapped), seat 2 with
// two tapped 2/2 fliers that untap for its turn.
func crackBoard(t *testing.T, life int) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Mulldrifter", 3, 2, keywords("flying")),
		creature(cardID(2), 0, "Thopter", 1, 1, keywords("flying")),
		creature(cardID(900), 2, "Thopter", 2, 2, keywords("flying"), tapped()),
		creature(cardID(901), 2, "Thopter", 2, 2, keywords("flying"), tapped()),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(23, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(2), 1),
	}
}

func TestAttackerStaysHomeAgainstALethalCrackBack(t *testing.T) {
	v, moves := crackBoard(t, 2)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Pass") {
		t.Fatalf("decided %q (%s); at 2 life the fliers stay home", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackKeepsBlockers = false })
	if got := chose(t, in, off); !strings.Contains(got, "Attack") {
		t.Fatalf("knob off: decided %q (%s); want the old attack", got, off.Reason)
	}
}

// At 31 life the same crack-back costs little and the attack goes.
func TestAttackerSwingsAtAComfortableTotal(t *testing.T) {
	v, moves := crackBoard(t, 31)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Attack") {
		off := decideWith(t, in, func(c *heuristic.Config) { c.AttackKeepsBlockers = false })
		t.Fatalf("decided %q (%s); at 31 life the attack goes (off: %q %s)", got, d.Reason, chose(t, in, off), off.Reason)
	}
}

// An infect attacker counts its power against the poison budget: at 8
// poison a 3/3 infect is lethal, so the only blocker stays home.
func TestAttackerStaysHomeAgainstLethalPoison(t *testing.T) {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Bear", 2, 2),
		creature(cardID(900), 2, "Phyrexian Hydra", 3, 3, keywords("infect"), tapped()),
	}
	me := newSeat(0, withLife(30))
	me.Poison = 8
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(21, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Pass") {
		t.Fatalf("decided %q (%s); the Bear must block the infect Hydra", got, d.Reason)
	}
}
