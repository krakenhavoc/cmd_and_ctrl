package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// push_pings_test.go pins #6610's pings in the all-in kill check
// (push_pings.go, look42): the swing is planned with the pings the bot's
// open mana pays for, which activationKill then fires beside the
// unblocked attack.

// pushRodPing is the Rod's ping row; eng15's activation_kill_combat_test.go
// names its own.
const pushRodPing = "Rod: {2}: 1 damage to any target"

// pushPingBoard is the bot on 3 with a 5/5 Troll and a 2/2 Bear, an
// artifact whose "{2}: 1 damage to any target" lands can pay as often as
// they allow, and seat 1, the only opponent, on life with one untapped
// 3/3 Ogre: it blocks the Troll, the Bear connects for 2, and the
// crack-back puts the bot on 0 unless it keeps a blocker home.
func pushPingBoard(lands, life int) []protocol.CardView {
	rod := protocol.CardView{InstanceID: cardID(1), Name: "Rod", TypeLine: "Artifact",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: pushRodPing, ManaCost: "{2}", TargetMode: "any",
			Purpose: targetEntries(protocol.TargetPurposeView{Slot: 0, Damage: 1}),
		}}}
	return append([]protocol.CardView{rod,
		creature(cardID(10), 0, "Troll", 5, 5),
		creature(cardID(11), 0, "Bear", 2, 2),
		creature(cardID(20), 1, "Ogre", 3, 3)}, swamps(lands, 100)...)
}

// pushPingAttackers is the power pol sends at seat 1 on board.
func pushPingAttackers(t *testing.T, pol *heuristic.Policy, board []protocol.CardView, life int) int {
	t.Helper()
	return declareAll(t, pol, board, []int{3, life}, 0)[1]
}

func TestTheSwingCountsTheManaPings6610(t *testing.T) {
	// Six Swamps pay {2} three times: the Bear's 2 and 3 pings are seat 1's 5.
	if got := pushPingAttackers(t, heuristic.New(), pushPingBoard(6, 5), 5); got < 7 {
		t.Errorf("seat 1 on 5, three pings paid: %d power sent, want the Troll and the Bear (7)", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.RepeatedActivationKills = false })
	if got := pushPingAttackers(t, off, pushPingBoard(6, 5), 5); got >= 7 {
		t.Errorf("RepeatedActivationKills off: %d power sent; the test no longer shows the change", got)
	}
	// Four Swamps pay two pings: 2 + 2 is short of 5, so the bot keeps a blocker.
	if got := pushPingAttackers(t, heuristic.New(), pushPingBoard(4, 5), 5); got >= 7 {
		t.Errorf("two pings at a seat on 5: %d power sent, want a blocker kept home", got)
	}
}

// TestTheCountedPingsAreFired6610: the swing above, the Ogre on the
// Troll and the Bear unblocked. After damage seat 1 is on 3, and the
// three pings the six Swamps pay take it (activationKill).
func TestTheCountedPingsAreFired6610(t *testing.T) {
	board := pushPingBoard(6, 3)
	for i := range board {
		switch board[i].Name {
		case "Troll", "Bear":
			board[i].AttackingTarget, board[i].Tapped = seatID(1).String(), true
		}
	}
	for _, step := range []string{"declare_blockers", "combat_damage", "end_combat"} {
		life := 5
		if step != "declare_blockers" {
			life = 3
		}
		for i := range board {
			if board[i].Name == "Ogre" {
				board[i].BlockingTarget = ""
				if step == "declare_blockers" {
					board[i].BlockingTarget = cardID(10)
				}
			}
		}
		v := newView([]protocol.PlayerView{newSeat(0, withLife(3)), newSeat(1, withLife(life))},
			withBattlefield(board...), withTurn(33, 0, step))
		cost := &legal.MoveCost{Mana: "{2}"}
		in := input(0, v, passMove(0),
			activateMove(t, 0, cardID(1), pushRodPing, cost, playerTarget(1)))
		d := decide(t, heuristic.New(), in)
		t.Logf("%s: %q (%s)", step, chose(t, in, d), d.Reason)
		if step != "declare_blockers" && chose(t, in, d) != pushRodPing {
			t.Errorf("%s, seat 1 on 3 and three pings paid: chose %q (%s); want the ping", step, chose(t, in, d), d.Reason)
		}
	}
}

// TestTheSwingCountsACountedDrain6610: the Rod's row is a counted loss,
// one for each Spider the bot controls (Ishkanah's), and the Troll and
// the Bear are Spiders. Six Swamps pay it three times for 2 each: the
// Bear's 2 and the 6 are seat 1's 8.
func TestTheSwingCountsACountedDrain6610(t *testing.T) {
	board := pushPingBoard(6, 8)
	for i := range board {
		switch board[i].Name {
		case "Rod":
			board[i].ActivatedAbilities[0].Purpose = targetEntries(protocol.TargetPurposeView{Slot: 0, LifeLossPerControlled: "spider"})
		case "Troll", "Bear":
			board[i].TypeLine = "Creature — Spider"
		}
	}
	if got := pushPingAttackers(t, heuristic.New(), board, 8); got < 7 {
		t.Errorf("seat 1 on 8, three two-Spider drains paid: %d power sent, want the Troll and the Bear (7)", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.RepeatedActivationKills = false })
	if got := pushPingAttackers(t, off, board, 8); got >= 7 {
		t.Errorf("RepeatedActivationKills off: %d power sent; the test no longer shows the change", got)
	}
}

// TestTheMainPhaseKeepsThePingMana6610: the same board before combat,
// with a {4} 4/4 in hand. Cast, it leaves two Swamps: one ping, and the
// Bear's 2 and 1 are short of seat 1's 5. The bot goes to combat instead
// and casts it after. With seat 1 on 9 nothing kills, and it is cast.
func TestTheMainPhaseKeepsThePingMana6610(t *testing.T) {
	in := func(life int) aiseat.Input {
		golem := creature(cardID(30), 0, "Golem", 4, 4)
		golem.ManaCost = "{4}"
		golem.TypeLine = "Artifact Creature — Golem"
		v := newView([]protocol.PlayerView{newSeat(0, withLife(3), withHand(golem)), newSeat(1, withLife(life))},
			withBattlefield(pushPingBoard(6, life)...), withTurn(33, 0, "precombat_main"))
		return input(0, v, passMove(0), castMove(t, 0, golem.InstanceID, "Cast Golem"))
	}
	if got := chose(t, in(5), decide(t, heuristic.New(), in(5))); got == "Cast Golem" {
		t.Errorf("seat 1 on 5, the pings beside the swing kill: the bot cast the Golem and spent their mana")
	}
	off := withConfig(func(c *heuristic.Config) { c.RepeatedActivationKills = false })
	if got := chose(t, in(5), decide(t, off, in(5))); got != "Cast Golem" {
		t.Errorf("RepeatedActivationKills off: chose %q; the test no longer shows the change", got)
	}
	if got := chose(t, in(9), decide(t, heuristic.New(), in(9))); got != "Cast Golem" {
		t.Errorf("seat 1 on 9, no kill: chose %q, want the Golem", got)
	}
}
