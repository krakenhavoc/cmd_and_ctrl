package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_tax_test.go pins #7121's Config.KillPaysAttackTax (kill_tax.go).

func killTaxPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.KillPaysAttackTax = on
	return heuristic.NewWithConfig(cfg)
}

func beasts(n, from int) []protocol.CardView {
	out := make([]protocol.CardView, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, creature(cardID(from+i), 0, "Beast", 6, 6))
	}
	return out
}

// Seed 124803, round 10, at a readable size. Seat 1 is on 10 with no
// blockers, but the bot may not attack it this turn (it took Orzhov
// Advokist's counters: the engine offers no attack at seat 1). Seat 2 is
// on 15 behind two 1/1s, which five 6/6s kill. With the switch off both
// seats are in the push, the trim keeps seat 1 (the least life left) and
// no attack is made; with it on the swing goes at seat 2.
func TestTheKillPushIgnoresASeatNoAttackIsOfferedAt(t *testing.T) {
	bf := append(beasts(5, 10),
		creature(cardID(30), 2, "Soldier", 1, 1),
		creature(cardID(31), 2, "Soldier", 1, 1),
	)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(60)), newSeat(1, withLife(10)), newSeat(2, withLife(15)), newSeat(3, withLife(40))},
		withBattlefield(bf...), withTurn(10, 0, "declare_attackers"),
	)
	moves := []legal.Move{passMove(0)}
	for i := 0; i < 5; i++ {
		moves = append(moves, attackMove(t, 0, cardID(10+i), 2), attackMove(t, 0, cardID(10+i), 3))
	}
	in := input(0, v, moves...)
	on := decide(t, killTaxPolicy(true), in)
	if got := chose(t, in, on); !strings.HasPrefix(got, "Attack Seat2 ") || !strings.Contains(on.Reason, "all-in for the kill") {
		t.Errorf("switch on: chose %q (%s); want the all-in swing at seat 2, which five 6/6s kill", got, on.Reason)
	}
	off := decide(t, killTaxPolicy(false), in)
	if got := chose(t, in, off); strings.HasPrefix(got, "Attack Seat2 ") && strings.Contains(off.Reason, "all-in for the kill") {
		t.Errorf("switch off: chose %q (%s); the test no longer shows the difference", got, off.Reason)
	}
}

// Seat 1 is on 10 with no blockers behind Propaganda's {2}, and the bot
// has two untapped lands: each attack at seat 1 is offered, but the mana
// pays for one 6/6, not the two the kill needs. Seat 2 is on 15 behind
// two 1/1s. With the switch the push goes at seat 2; off, it stays on
// seat 1, the least life left, where the bot cannot pay for the kill.
func TestTheKillPushCountsOnlyTheAttackersTheTaxPaysFor(t *testing.T) {
	bf := append(finisherForests(2, 40), beasts(5, 10)...)
	bf = append(bf, propaganda(cardID(29), 1),
		creature(cardID(30), 2, "Soldier", 1, 1),
		creature(cardID(31), 2, "Soldier", 1, 1),
	)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(60)), newSeat(1, withLife(10)), newSeat(2, withLife(15)), newSeat(3, withLife(40))},
		withBattlefield(bf...), withTurn(10, 0, "declare_attackers"),
		func(v *protocol.GameView) {
			v.Turn.AttackTargets = []protocol.AttackTargetView{
				{Kind: "player", ID: seatID(1).String(), Tax: "{2}"},
				{Kind: "player", ID: seatID(2).String()},
				{Kind: "player", ID: seatID(3).String()},
			}
		},
	)
	moves := []legal.Move{passMove(0)}
	for i := 0; i < 5; i++ {
		taxed := attackMove(t, 0, cardID(10+i), 1)
		taxed.Cost = &legal.MoveCost{Mana: "{2}"}
		moves = append(moves, taxed, attackMove(t, 0, cardID(10+i), 2), attackMove(t, 0, cardID(10+i), 3))
	}
	in := input(0, v, moves...)
	on := decide(t, killTaxPolicy(true), in)
	if got := chose(t, in, on); !strings.HasPrefix(got, "Attack Seat2 ") || !strings.Contains(on.Reason, "all-in for the kill") {
		t.Errorf("switch on: chose %q (%s); want the all-in swing at seat 2", got, on.Reason)
	}
	off := decide(t, killTaxPolicy(false), in)
	if got := chose(t, in, off); !strings.HasPrefix(got, "Attack Seat1 ") {
		t.Errorf("switch off: chose %q (%s); the test no longer shows the difference", got, off.Reason)
	}
}

// The kill search before combat: five Forests pay for Overrun, and four
// Bears at 5/5 trample kill seat 1 on 18 with no blockers, but seat 1's
// Propaganda wants {2} a Bear and Overrun leaves no mana. With the
// switch Overrun is no lethal line; with three more Forests it is again
// (two Bears paid for, 10 trample is not 18; all four need {8}).
func TestTheKillSearchPaysTheAttackTaxFromWhatTheLineLeaves(t *testing.T) {
	over := overrunCard(cardID(1))
	bears := []protocol.CardView{
		creature(cardID(20), 0, "Bear", 2, 2), creature(cardID(21), 0, "Bear", 2, 2),
		creature(cardID(22), 0, "Bear", 2, 2), creature(cardID(23), 0, "Bear", 2, 2),
	}
	board := func(forests int) []protocol.CardView {
		bf := append(finisherForests(forests, 40), bears...)
		return append(bf, propaganda(cardID(30), 1))
	}
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Overrun")}
	view := func(forests int) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0, withHand(over)), newSeat(1, withLife(18)), newSeat(2, withLife(40))},
			withBattlefield(board(forests)...), withTurn(9, 0, "precombat_main"))
	}
	if _, why := decideOn(t, killTaxPolicy(true), view(5), moves...); strings.Contains(why, "lethal line") {
		t.Errorf("switch on, five Forests: Overrun leaves nothing for Propaganda: %s", why)
	}
	if _, why := decideOn(t, killTaxPolicy(false), view(5), moves...); !strings.Contains(why, "lethal line") {
		t.Errorf("switch off, five Forests: want the old lethal line, the test no longer shows the difference: %s", why)
	}
	if _, why := decideOn(t, killTaxPolicy(true), view(13), moves...); !strings.Contains(why, "lethal line") {
		t.Errorf("switch on, thirteen Forests: eight left pay for all four Bears: %s", why)
	}
}
