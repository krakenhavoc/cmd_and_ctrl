package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_next_kill_test.go pins #6609's second slice
// (Config.AttackTowardKill): damage that brings a seat within next
// turn's kill is worth more than the same damage at a bigger threat.

// nextKillBoard is judged-8a6f4471-1143-s0 cut down: two open seats,
// seat 1 low with one tapped blocker, seat 2 on 14 with a tapped 3/3,
// and seat 3, the threat, behind an untapped blocker. I have three
// Goblins, six tapped Mountains and a Purphoros whose {2}{R} gives my
// creatures +1/+0, which the two-turn race does not count.
func nextKillBoard(seat1 ...func(*protocol.PlayerView)) protocol.GameView {
	purphoros := protocol.CardView{InstanceID: cardID(10), Name: "Purphoros", Controller: seatID(0).String(), Owner: seatID(0).String(),
		TypeLine: "Legendary Enchantment",
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Label: "{2}{R}: Creatures you control get +1/+0 until end of turn.",
			ManaCost: "{2}{R}", Purpose: &protocol.PurposeView{TeamPump: &protocol.PumpView{Power: 1}}}}}
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Goblin", 1, 1),
		creature(cardID(2), 0, "Goblin", 1, 1),
		creature(cardID(3), 0, "Goblin", 1, 1),
		purphoros,
		land(cardID(20), 0, tapped()), land(cardID(21), 0, tapped()), land(cardID(22), 0, tapped()),
		land(cardID(23), 0, tapped()), land(cardID(24), 0, tapped()), land(cardID(25), 0, tapped()),
		creature(cardID(900), 1, "Tatyova", 2, 2, tapped()),
		creature(cardID(901), 2, "Ape", 3, 3, tapped()),
		creature(cardID(902), 3, "Y'shtola", 2, 4, keywords("vigilance")),
		creature(cardID(903), 3, "Loran", 2, 1, tapped()),
	}
	s1 := newSeat(1, withLife(7))
	for _, o := range seat1 {
		o(&s1)
	}
	return newView([]protocol.PlayerView{newSeat(0, withLife(30)), s1, newSeat(2, withLife(14)), newSeat(3, withHandCount(6))},
		withBattlefield(cards...), withTurn(23, 0, "declare_attackers"))
}

// nextKillMoves is each Goblin's attack at either seat.
func nextKillMoves(t *testing.T) []legal.Move {
	moves := []legal.Move{passMove(0)}
	for i := 1; i <= 3; i++ {
		moves = append(moves, attackMove(t, 0, cardID(i), 1), attackMove(t, 0, cardID(i), 2), attackMove(t, 0, cardID(i), 3))
	}
	return moves
}

// One Goblin puts seat 1 on 6, and next turn the Goblins, pumped twice,
// connect for 6 past its one blocker.
func TestGoblinsSetUpNextTurnsKill(t *testing.T) {
	v := nextKillBoard()
	in := input(0, v, nextKillMoves(t)...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") {
		t.Fatalf("decided %q (%s); the Goblin goes at the seat it sets up to die", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttackTowardKill = false })
	if got := chose(t, in, off); strings.Contains(got, "Seat1") {
		t.Fatalf("knob off: decided %q (%s); want the old pick", got, off.Reason)
	}
}

// At 10 life the Goblins cannot bring seat 1 within reach (3 + 6 < 10),
// so there is nothing to set up.
func TestNoKillToSetUpOutOfReach(t *testing.T) {
	v := nextKillBoard(withLife(10))
	in := input(0, v, nextKillMoves(t)...)
	d := decideWith(t, in, nil)
	if strings.Contains(d.Reason, "next turn's kill") {
		t.Fatalf("decided %q (%s); no kill to set up at 10", chose(t, in, d), d.Reason)
	}
}

// The commander-damage track: my 5/5 commander has dealt seat 1 12, so
// 5 more now leaves 4, less than it deals alone next turn into an empty
// board, though seat 1 is on 40.
func TestCommanderSetsUpCommanderDamageKill(t *testing.T) {
	cmdr := creature(cardID(1), 0, "Commander", 5, 5, commander())
	cards := []protocol.CardView{
		cmdr,
		creature(cardID(901), 2, "Ape", 3, 3, tapped()),
	}
	s1 := newSeat(1)
	s1.CommanderDamage = map[string]int{cardID(1): 12}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), s1, newSeat(2)},
		withBattlefield(cards...), withTurn(23, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(1), 2))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") || !strings.Contains(d.Reason, "commander damage") {
		t.Fatalf("decided %q (%s); the commander goes for its own kill", got, d.Reason)
	}
}
