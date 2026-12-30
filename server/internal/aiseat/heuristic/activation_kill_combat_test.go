package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_kill_combat_test.go is activationKill with the unblocked
// attack counted (#6610, eng15): in the bot's own declare blockers step,
// a mana-cost ping that is short alone kills beside the damage its
// unblocked attackers will deal.

const rodPing = "Rod: {2}: 1 damage to any target"

// rodBoard is a 5/5 Troll attacking seat 1 (on life) unblocked, a Wall
// of seat 1's blocking nothing of ours, and an artifact whose "{2}: 1
// damage to any target" lands can pay as often as they allow.
func rodBoard(t *testing.T, lands, life int, step string) aiseat.Input {
	t.Helper()
	rod := protocol.CardView{InstanceID: cardID(1), Name: "Rod", TypeLine: "Artifact",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: rodPing, ManaCost: "{2}", TargetMode: "any",
			Purpose: targetEntries(protocol.TargetPurposeView{Slot: 0, Damage: 1}),
		}}}
	troll := creature(cardID(2), 0, "Troll", 5, 5)
	if step == "declare_blockers" {
		troll.AttackingTarget = seatID(1).String()
		troll.Tapped = true
	}
	board := append([]protocol.CardView{rod, troll, creature(cardID(20), 1, "Wall", 0, 6)}, swamps(lands, 100)...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(life)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, step))
	cost := &legal.MoveCost{Mana: "{2}"}
	return input(0, v, passMove(0),
		activateMove(t, 0, rod.InstanceID, rodPing, cost, playerTarget(2)),
		activateMove(t, 0, rod.InstanceID, rodPing, cost, playerTarget(1)))
}

func TestAManaPingBesideTheUnblockedAttackKills(t *testing.T) {
	// Four Swamps pay {2} twice: 2 pings and the Troll's 5 take seat 1's 7.
	in := rodBoard(t, 4, 7, "declare_blockers")
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != rodPing || !strings.Contains(d.Reason, "unblocked attack") ||
		!strings.Contains(string(in.Moves[d.Index].Params), seatID(1).String()) {
		t.Fatalf("seat 1 on 7, Troll unblocked, two pings paid: chose %q (%s); want the ping at seat 1", got, d.Reason)
	}
	// The second window: one ping is on the stack and two Swamps pay the other.
	in = rodBoard(t, 2, 7, "declare_blockers")
	in.View.StackItems = []protocol.StackItemView{{
		ID: cardID(90), Kind: "activated", Controller: seatID(0).String(), SourceCardID: cardID(1), Label: rodPing,
		Targets: []protocol.TargetRefView{{Kind: "player", ID: seatID(1).String()}},
	}}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != rodPing || !strings.Contains(d.Reason, "activation kill") {
		t.Errorf("one ping on the stack, one paid: chose %q (%s); want the second ping", chose(t, in, d), d.Reason)
	}
	// Two Swamps pay one ping: 1 + 5 is short of 7.
	if d := decide(t, heuristic.New(), rodBoard(t, 2, 7, "declare_blockers")); strings.Contains(d.Reason, "activation kill") {
		t.Errorf("one ping and the Troll at a seat on 7: %q", d.Reason)
	}
	// Before combat nothing is attacking: two pings are short of 7.
	if d := decide(t, heuristic.New(), rodBoard(t, 4, 7, "precombat_main")); strings.Contains(d.Reason, "activation kill") {
		t.Errorf("precombat, two pings at a seat on 7: %q", d.Reason)
	}
	// The Troll alone kills a seat on 5: the pings are not needed.
	if d := decide(t, heuristic.New(), rodBoard(t, 4, 5, "declare_blockers")); strings.Contains(d.Reason, "activation kill") {
		t.Errorf("the attack alone kills seat 1 on 5: %q", d.Reason)
	}
	// Without PingKills the attack is not counted.
	off := withConfig(func(c *heuristic.Config) { c.PingKills = false })
	if d := decide(t, off, rodBoard(t, 4, 7, "declare_blockers")); strings.Contains(d.Reason, "activation kill") {
		t.Errorf("PingKills off: %q", d.Reason)
	}
}
