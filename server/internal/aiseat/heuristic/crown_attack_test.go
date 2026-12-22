package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crown_attack_test.go pins Config.AttackForCrown (#7225): an attack
// that connects on the seat holding the monarch or the initiative goes
// there, for the crown its combat damage takes (CR 725.2, CR 726.3a).

// crownBoard is seed 310010's turn 4 in small: my 2/4 Stella Lee and
// three opponents with nothing untapped, so every seat is open. Seat 3
// holds what crown sets. extra cards join the battlefield.
func crownBoard(t *testing.T, crown func(v *protocol.GameView), extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	cards := append([]protocol.CardView{creature(cardID(1), 0, "Stella Lee, Wild Card", 2, 4)}, extra...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(4, 0, "declare_attackers"))
	if crown != nil {
		crown(&v)
	}
	return input(0, v,
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(1), 3),
	)
}

func monarchAt(s int) func(v *protocol.GameView) {
	return func(v *protocol.GameView) { v.Monarch = seatID(s).String() }
}

func initiativeAt(s int) func(v *protocol.GameView) {
	return func(v *protocol.GameView) { v.Initiative = seatID(s).String() }
}

func crownBlind(c *heuristic.Config) { c.AttackForCrown = false }

// atMove is the label of the attack at seat 3; attackMove names seat i
// "Seat<i>".
func atMove() string { return "Attack Seat3 with " + cardID(1) }

// TestCrownAttackGoesAtTheMonarch: seat 3 is last in the threat order,
// so the attack goes elsewhere without the switch and at the monarch
// with it.
func TestCrownAttackGoesAtTheMonarch(t *testing.T) {
	for _, tc := range []struct {
		name  string
		crown func(v *protocol.GameView)
		why   string
	}{
		{"monarch", monarchAt(3), "takes the monarch"},
		{"initiative", initiativeAt(3), "takes the initiative"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := crownBoard(t, tc.crown)
			if off := decideWith(t, in, crownBlind); chose(t, in, off) == atMove() {
				t.Fatalf("switch off already decided %q (%s); the board does not test the switch", chose(t, in, off), off.Reason)
			}
			d := decideWith(t, in, nil)
			if chose(t, in, d) != atMove() || !strings.Contains(d.Reason, tc.why) {
				t.Fatalf("decided %q (%s); want %q for %s", chose(t, in, d), d.Reason, atMove(), tc.why)
			}
		})
	}
}

// TestCrownAttackNeedsToConnect: a 2/2 at the monarch's home can block
// the attacker, so the crown is not priced and the choice is the
// switch-off one.
func TestCrownAttackNeedsToConnect(t *testing.T) {
	in := crownBoard(t, monarchAt(3), creature(cardID(903), 3, "Guard", 2, 2))
	on, off := decideWith(t, in, nil), decideWith(t, in, crownBlind)
	if chose(t, in, on) != chose(t, in, off) || strings.Contains(on.Reason, "takes the") {
		t.Fatalf("decided %q (%s) with the switch and %q (%s) without; want the same, no crown", chose(t, in, on), on.Reason, chose(t, in, off), off.Reason)
	}
}

// TestCrownAttackOncePerCombat: a creature of mine already attacks the
// monarch, so the next attacker earns nothing more for the crown.
func TestCrownAttackOncePerCombat(t *testing.T) {
	in := crownBoard(t, monarchAt(3), creature(cardID(2), 0, "Goblin", 1, 1, tapped(), attacking(3)))
	on, off := decideWith(t, in, nil), decideWith(t, in, crownBlind)
	if strings.Contains(on.Reason, "takes the") || chose(t, in, on) != chose(t, in, off) {
		t.Fatalf("decided %q (%s) with the switch and %q (%s) without; want the same, no second crown", chose(t, in, on), on.Reason, chose(t, in, off), off.Reason)
	}
}

// TestCrownAttackNotMine: the bot holding the monarch prices nothing.
func TestCrownAttackNotMine(t *testing.T) {
	in := crownBoard(t, monarchAt(0))
	on, off := decideWith(t, in, nil), decideWith(t, in, crownBlind)
	if chose(t, in, on) != chose(t, in, off) {
		t.Fatalf("decided %q with the switch and %q without; want the same", chose(t, in, on), chose(t, in, off))
	}
}
