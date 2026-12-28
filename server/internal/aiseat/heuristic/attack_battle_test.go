package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_battle_test.go pins Config.AttackOwnBattles (#9673): an attack
// at a battle the bot controls is priced by the defense it removes, of
// what its transformed face is worth.

// siege is an Invasion of Dominaria-like Siege: defense counters, an
// opponent protecting it, and a 4/4 flier on its back face.
func siege(id string, controller, protector, defense int) protocol.CardView {
	b := creature(id, controller, "Invasion of Dominaria", 0, 0)
	b.TypeLine = "Battle — Siege"
	b.ManaCost = "{2}{W}"
	b.Counters = map[string]int{"defense": defense}
	b.Defense = defense
	b.ProtectorPlayer = seatID(protector).String()
	b.Faces = []protocol.CardFaceView{
		{Name: "Invasion of Dominaria", TypeLine: "Battle — Siege", ManaCost: "{2}{W}"},
		{Name: "Serra Faithkeeper", TypeLine: "Creature — Angel", Power: 4, Toughness: 4},
	}
	return b
}

// siegeBoard is judged119's seed 11910122 cut down: my 5/5 and nobody
// with a creature, every opponent on 40, and my Siege on 3 that seat 1
// protects.
func siegeBoard(t *testing.T, extra ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := append([]protocol.CardView{
		creature(cardID(1), 0, "Edgar Markov", 5, 5),
		siege(cardID(900), 0, 1, 3),
	}, extra...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(16, 0, "declare_attackers"))
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(1), 3),
		walkerAttackMove(t, 0, cardID(1), cardID(900), "Invasion of Dominaria"),
	}
}

func TestAttackDefeatsTheBotsOwnSiege(t *testing.T) {
	v, moves := siegeBoard(t)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Invasion") {
		t.Fatalf("decided %q (%s); want the attack that defeats the Siege", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackOwnBattles = false })
	if got := chose(t, in, off); strings.Contains(got, "Invasion") {
		t.Fatalf("switch off: decided %q (%s); want no attack at a battle", got, off.Reason)
	}
}

// Another opponent's Siege is theirs to defeat: the bot does not help.
func TestNoAttackAtAnOpponentsSiege(t *testing.T) {
	v, moves := siegeBoard(t)
	v.Battlefield.Cards[1] = siege(cardID(900), 2, 1, 3)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Invasion") {
		t.Fatalf("decided %q (%s); want no attack at an opponent's battle", got, d.Reason)
	}
}

// A second attacker adds nothing once the first defeats it.
func TestNoOverkillOnASiege(t *testing.T) {
	first := creature(cardID(2), 0, "Vampire", 3, 3, func(c *protocol.CardView) { c.AttackingTarget = cardID(900) })
	v, moves := siegeBoard(t, first)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Invasion") {
		t.Fatalf("decided %q (%s); want the second attacker at a player", got, d.Reason)
	}
}

// The protector's blocker that kills the attacker for free keeps the
// defense: no attack into it.
func TestAttackAtAGuardedSiegeIsPricedByTheBlock(t *testing.T) {
	v, moves := siegeBoard(t, creature(cardID(901), 1, "Wall", 0, 8), creature(cardID(902), 1, "Ogre", 7, 7))
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.Contains(got, "Invasion") {
		t.Fatalf("decided %q (%s); want no attack into a free kill", got, d.Reason)
	}
}
