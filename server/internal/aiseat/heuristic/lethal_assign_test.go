package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_assign_test.go — #8567: judged99's seed 9990105, round 7. Three
// fliers of 29, 28 and 25 power against seats on 20, 27 and 29 kill all
// three only as 29 at 29, 28 at 27 and 25 at 20.

func assignDemonTable(t *testing.T, extra ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	bf := append([]protocol.CardView{
		creature(cardID(1), 0, "Vampire Demon", 29, 28, keywords("flying")),
		creature(cardID(2), 0, "Vampire Demon", 28, 27, keywords("flying")),
		creature(cardID(3), 0, "Vampire Demon", 25, 24, keywords("flying")),
	}, extra...)
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(32)),
		newSeat(1, withLife(20)),
		newSeat(2, withLife(27)),
		newSeat(3, withLife(29)),
	}, withBattlefield(bf...), withTurn(7, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0)}
	for i := 1; i <= 3; i++ {
		for seat := 1; seat <= 3; seat++ {
			moves = append(moves, attackMove(t, 0, cardID(i), seat))
		}
	}
	return v, moves
}

// assignedSeatOf is the seat each attacker of the three-kill assignment goes
// at.
var assignedSeatOf = map[string]string{
	cardID(1): seatID(3).String(),
	cardID(2): seatID(2).String(),
	cardID(3): seatID(1).String(),
}

func TestAttackersAreAssignedToEveryKill(t *testing.T) {
	v, moves := assignDemonTable(t)
	off := withConfig(func(c *heuristic.Config) { c.AssignSeparateKills = false })
	if i, why := decideOn(t, off, v, moves...); assignedSeatOf[decodeAttacker(t, moves[i])] == decodeTarget(t, moves[i]) {
		t.Fatalf("with the switch off it chose %q (%s), already part of the assignment; the test proves nothing", moves[i].Label, why)
	}
	// Declare each pick and decide again until the bot passes.
	for range 3 {
		i, why := decideOn(t, heuristic.New(), v, moves...)
		if moves[i].Kind == "pass" {
			break
		}
		a, s := decodeAttacker(t, moves[i]), decodeTarget(t, moves[i])
		if assignedSeatOf[a] != s {
			t.Fatalf("chose %q (%s); want the attacker at %s", moves[i].Label, why, assignedSeatOf[a])
		}
		for k := range v.Battlefield.Cards {
			if c := &v.Battlefield.Cards[k]; c.InstanceID == a {
				c.AttackingTarget, c.Tapped = s, true
			}
		}
		var rest []legal.Move
		for _, m := range moves {
			if m.Kind == "pass" || decodeAttacker(t, m) != a {
				rest = append(rest, m)
			}
		}
		moves = rest
	}
	if len(moves) != 1 {
		t.Errorf("%d attack moves left undeclared; want all three Demons sent", len(moves)-1)
	}
}

// TestAssignmentSkipsAnAttackABlockerMeets: with a reach blocker at the
// seat on 29, no Demon is unblockable there, so at most two kills are past
// every blocker and the first is one of them.
func TestAssignmentSkipsAnAttackABlockerMeets(t *testing.T) {
	spider := creature(cardID(20), 3, "Giant Spider", 2, 4, keywords("reach"))
	v, moves := assignDemonTable(t, spider)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if got := decodeTarget(t, moves[i]); got == seatID(3).String() {
		t.Errorf("chose %q (%s); the seat on 29 has a reach blocker", moves[i].Label, why)
	}
}
