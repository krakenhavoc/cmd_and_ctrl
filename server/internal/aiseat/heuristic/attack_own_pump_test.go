package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_own_pump_test.go — #7638: an attacker's own team pump counts in
// the price of its attack (Config.AttackPricesOwnPumps), and a sweep that
// depends on the defending player picks the seat (Config.SweepPicksSeat).

// vampirePumper is Edgar Markov's attack: a 4/4 first striker whose
// trigger puts a +1/+1 counter on each creature of subtype.
func vampirePumper(id, subtype string) protocol.CardView {
	c := creature(id, 0, "Edgar Markov", 4, 4, keywords("first strike"))
	c.TypeLine = "Legendary Creature — Vampire Knight"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
		Fires: "self_attacks", TeamPump: &protocol.PumpView{Power: 1, Toughness: 1}, TeamPumpSubtype: subtype,
	}}}
	return c
}

func pumpAttackBoard(t *testing.T, target int, cards ...protocol.CardView) aiseat.Input {
	t.Helper()
	moves := []legal.Move{passMove(0)}
	for _, c := range cards {
		if c.Owner == seatID(0).String() && c.AttackingTarget == "" {
			for seat := 1; seat <= target; seat++ {
				moves = append(moves, attackMove(t, 0, c.InstanceID, seat))
			}
		}
	}
	return input(0, newView([]protocol.PlayerView{newSeat(0, withLife(34)), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(cards...), withTurn(10, 0, "declare_attackers")), moves...)
}

func TestAnAttackIsPricedWithItsOwnPump(t *testing.T) {
	noPump := func(c *heuristic.Config) { c.AttackPricesOwnPumps = false }
	cases := []struct {
		name    string
		subtype string
		blocker protocol.CardView
		tweak   func(*heuristic.Config)
		attacks bool
	}{
		{"pumped to 5/5, first strike kills the blocker", "Vampire", creature(cardID(100), 1, "Triumph", 5, 5), nil, true},
		{"switch off", "Vampire", creature(cardID(100), 1, "Triumph", 5, 5), noPump, false},
		{"the pump does not reach the attacker", "Goblin", creature(cardID(100), 1, "Triumph", 5, 5), nil, false},
		{"the blocker still wins", "Vampire", creature(cardID(100), 1, "Wurm", 6, 6), nil, false},
	}
	for _, c := range cases {
		in := pumpAttackBoard(t, 1, vampirePumper(cardID(1), c.subtype), c.blocker)
		d := decideWith(t, in, c.tweak)
		if got := strings.Contains(chose(t, in, d), "Attack"); got != c.attacks {
			t.Errorf("%s: chose %q (%s), want attack %v", c.name, chose(t, in, d), d.Reason, c.attacks)
		}
	}
}

// A swing of two is under way at seat 2, and the third member's trigger
// kills everything at seat 1.
func TestASweepPicksItsSeatOverASwingUnderWay(t *testing.T) {
	board := func(toughness int) aiseat.Input {
		return pumpAttackBoard(t, 2,
			creature(cardID(2), 0, "Regal Leosaur", 2, 2, tapped(), attacking(2)),
			salamander(cardID(1)),
			creature(cardID(3), 0, "Resilient Wanderer", 2, 3, keywords("first strike")),
			creature(cardID(100), 1, "Rank Rat", 1, toughness), creature(cardID(101), 1, "Coral Eel", 2, toughness),
			creature(cardID(102), 2, "Nightshade Schemers", 3, 2, keywords("flying")))
	}
	in := board(1)
	want := "Attack Seat1 with " + cardID(1)
	if d := decideWith(t, in, nil); chose(t, in, d) != want {
		t.Errorf("chose %q (%s), want the seat the trigger clears", chose(t, in, d), d.Reason)
	}
	if d := decideWith(t, in, func(c *heuristic.Config) { c.SweepPicksSeat = false }); chose(t, in, d) == want {
		t.Errorf("switch off: chose %q (%s); the test no longer shows the difference", chose(t, in, d), d.Reason)
	}
	// Creatures the trigger doesn't kill: the swing under way goes on.
	in = board(3)
	if d := decideWith(t, in, nil); strings.Contains(chose(t, in, d), "Seat1") {
		t.Errorf("nothing dies at seat 1: chose %q (%s)", chose(t, in, d), d.Reason)
	}
}
