package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attacks_alone_test.go — #7450: what a creature attacking alone gets
// counts when it makes the kill (Config.AttacksAloneKill).

const loneReason = "attack: alone"

func squall(id string) protocol.CardView {
	c := creature(id, 0, "Squall, SeeD Mercenary", 3, 4, tapped())
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
		Fires: "creature_attacks_alone", LoneAttackerPump: &protocol.PumpView{Keywords: []string{"double strike"}},
	}}}
	return c
}

// Seat1 is at 3 life with a ground blocker and nothing that flies. The
// bot's flier and ground creature are 2/4 each.
func loneBoard(life int, extra ...protocol.CardView) protocol.GameView {
	cards := append([]protocol.CardView{
		creature(cardID(2), 0, "Glamer Spinners", 2, 4, keywords("flying")),
		creature(cardID(3), 0, "Bear", 2, 4),
		creature(cardID(100), 1, "Wall", 0, 6, keywords("defender")),
		creature(cardID(101), 1, "Giant", 5, 5),
	}, extra...)
	return newView([]protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(life)), newSeat(2, withLife(0))},
		withBattlefield(cards...), withTurn(8, 0, "declare_attackers"))
}

func loneInput(t *testing.T, v protocol.GameView) aiseat.Input {
	return input(0, v, passMove(0), attackMove(t, 0, cardID(2), 1), attackMove(t, 0, cardID(3), 1))
}

func isLone(d aiseat.Decision) bool { return strings.HasPrefix(d.Reason, loneReason) }

func TestSquallsDoubleStrikeMakesTheLoneAttackLethal(t *testing.T) {
	in := loneInput(t, loneBoard(3, squall(cardID(1))))
	on := decideWith(t, in, nil)
	if !isLone(on) || on.Index != 1 {
		t.Fatalf("decided %q (%s); want the flier alone at Seat1", chose(t, in, on), on.Reason)
	}
	if off := decideWith(t, in, func(c *heuristic.Config) { c.AttacksAloneKill = false }); isLone(off) {
		t.Fatalf("knob off: %q", off.Reason)
	}
	// Double strike deals 4; a seat at 5 lives, so nothing changes.
	in = loneInput(t, loneBoard(5, squall(cardID(1))))
	if d := decideWith(t, in, nil); isLone(d) {
		t.Errorf("at 5 life: %q; 4 damage is no kill", d.Reason)
	}
	// Nor for a seat with a flying blocker.
	in = loneInput(t, loneBoard(3, squall(cardID(1)), creature(cardID(102), 1, "Bird", 1, 1, keywords("flying"))))
	if d := decideWith(t, in, nil); isLone(d) {
		t.Errorf("into a flying blocker: %q", d.Reason)
	}
}

// Two permanents with exalted, one of them with two instances, are three
// triggers (CR 702.83a): a 2/4 flier hits for 5.
func TestEachInstanceOfExaltedCounts(t *testing.T) {
	hierarch := creature(cardID(1), 0, "Noble Hierarch", 0, 1, tapped(), keywords("exalted"))
	double := creature(cardID(4), 0, "Two of Them", 0, 1, tapped(), keywords("exalted", "exalted"))
	in := loneInput(t, loneBoard(5, hierarch, double))
	if d := decideWith(t, in, nil); !isLone(d) || d.Index != 1 {
		t.Errorf("decided %q (%s); want the flier alone for 5", chose(t, in, d), d.Reason)
	}
	in = loneInput(t, loneBoard(6, hierarch, double))
	if d := decideWith(t, in, nil); isLone(d) {
		t.Errorf("at 6 life: %q", d.Reason)
	}
}

// Once the flier is declared, nothing joins it, not even a vigilant
// flier that attacks for free: a second attacker undoes the double strike,
// and the two deal 3 of 4.
func TestNothingJoinsTheLoneKill(t *testing.T) {
	v := loneBoard(4, squall(cardID(1)), creature(cardID(4), 0, "Bird", 1, 1, keywords("flying", "vigilance")))
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].InstanceID == cardID(2) {
			v.Battlefield.Cards[i].AttackingTarget = seatID(1).String()
			v.Battlefield.Cards[i].Tapped = true
		}
	}
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(4), 1))
	if d := decideWith(t, in, nil); in.Moves[d.Index].Type != legal.TypePassPriority {
		t.Errorf("decided %q (%s); want no second attacker", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.AttacksAloneKill = false })
	if in.Moves[off.Index].Type == legal.TypePassPriority {
		t.Error("knob off: no second attacker either; the test no longer shows the difference")
	}
}

// A creature that has to attack would join the flier, and one that can't
// attack alone needs a companion: neither is a lone kill.
func TestNoLoneAttackWhenItCannotStayAlone(t *testing.T) {
	set := func(v protocol.GameView, id string, f func(*protocol.CardView)) protocol.GameView {
		for i := range v.Battlefield.Cards {
			if v.Battlefield.Cards[i].InstanceID == id {
				f(&v.Battlefield.Cards[i])
			}
		}
		return v
	}
	v := set(loneBoard(3, squall(cardID(1))), cardID(3), func(c *protocol.CardView) { c.MustAttack = true })
	if d := decideWith(t, loneInput(t, v), nil); isLone(d) {
		t.Errorf("beside a creature that must attack: %q", d.Reason)
	}
	v = set(loneBoard(3, squall(cardID(1))), cardID(2), func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "This creature can't attack alone."}}
	})
	if d := decideWith(t, loneInput(t, v), nil); isLone(d) {
		t.Errorf("a creature that can't attack alone: %q", d.Reason)
	}
}
