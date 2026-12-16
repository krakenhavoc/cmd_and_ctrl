package heuristic_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_walker_test.go pins Config.AttackPlaneswalkers (#6633):
// an attack at an opponent's planeswalker is priced by the loyalty it
// removes.

func walkerCard(id string, controller int, name string, loyalty int) protocol.CardView {
	w := creature(id, controller, name, 0, 0)
	w.TypeLine = "Legendary Planeswalker — Teferi"
	w.ManaCost = "{3}{W}{U}"
	w.Counters = map[string]int{"loyalty": loyalty}
	return w
}

func walkerAttackMove(t *testing.T, seat int, attacker, walker, name string) legal.Move {
	return legal.Move{
		Type: legal.TypeDeclareAttacker, Player: seatID(seat), Kind: legal.KindAttack,
		Label: fmt.Sprintf("Attack %s with %s", name, attacker), Source: uuid.MustParse(attacker),
		Params: mustJSON(t, map[string]string{"attacker": attacker, "target": walker}),
	}
}

// teferiBoard is judged-9dcccd09-726-s3 cut down: my 2/2 and nobody
// with a creature; seat 1 at 41 life controls Teferi on 1 loyalty.
func teferiBoard(t *testing.T, loyalty int, extra ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := append([]protocol.CardView{
		creature(cardID(1), 0, "Coruscation Mage", 2, 2),
		walkerCard(cardID(900), 1, "Teferi", loyalty),
	}, extra...)
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	seats[1].Life = 41
	v := newView(seats, withBattlefield(cards...), withTurn(16, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(1), 3),
		walkerAttackMove(t, 0, cardID(1), cardID(900), "Teferi"),
	}
}

func TestAttackKillsAPlaneswalkerOnOneLoyalty(t *testing.T) {
	v, moves := teferiBoard(t, 1)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Teferi") {
		t.Fatalf("decided %q (%s); want the attack that kills Teferi", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackPlaneswalkers = false })
	if got := chose(t, in, off); strings.Contains(got, "Teferi") {
		t.Fatalf("knob off: decided %q (%s); want no attack at a planeswalker", got, off.Reason)
	}
}

// A blocker that kills the attacker for free keeps the loyalty: the
// attack is priced below passing.
func TestAttackAtAGuardedPlaneswalkerIsPricedByTheBlock(t *testing.T) {
	v, moves := teferiBoard(t, 1, creature(cardID(901), 1, "Wall", 0, 6))
	v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(902), 1, "Ogre", 5, 5))
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Teferi") {
		t.Fatalf("decided %q (%s); want no attack into a free kill", got, d.Reason)
	}
}

// A second attacker at the same planeswalker adds nothing once the
// first already removes all its loyalty.
func TestNoOverkillOnAPlaneswalker(t *testing.T) {
	first := creature(cardID(2), 0, "Bear", 2, 2, func(c *protocol.CardView) { c.AttackingTarget = cardID(900) })
	v, moves := teferiBoard(t, 1, first)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Teferi") {
		t.Fatalf("decided %q (%s); want the second attacker at a player", got, d.Reason)
	}
}
