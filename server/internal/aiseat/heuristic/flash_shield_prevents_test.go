package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_shield_prevents_test.go is #10373 (commander_shield.go's
// flashShieldPrevents): a flash shield cast after blocks against a hit
// that doesn't kill.

// growingSquire is Selfless Squire as the catalog declares it since
// #10373, with its +1/+1 counters from prevented damage.
func growingSquire(id string) protocol.CardView {
	c := squire(id)
	c.ManaCost = "{3}{W}"
	c.Purpose.PreventsOnlyDamageToYou = true
	c.Purpose.GrowsFromPreventedDamage = true
	return c
}

// zinniaHit is seed 16010001 (F1), round 8, seq 1480 cut down: the bot on
// 21 with Selfless Squire and four lands open, blocks declared (none),
// and blc-family-matters' Zinnia (4/3 flying) and two first-strike
// Phyrexian Golems (3/3) unblocked at it: 10 damage. golems sets how many
// Golems attack.
func zinniaHit(t *testing.T, step string, golems int, sq protocol.CardView) aiseat.Input {
	t.Helper()
	zinnia := creature(cardID(1), 1, "Zinnia, Valley's Voice", 4, 3, keywords("flying"))
	zinnia.IsCommander = true
	zinnia.AttackingTarget = seatID(0).String()
	board := []protocol.CardView{zinnia}
	for i := range golems {
		g := creature(cardID(2+i), 1, "Phyrexian Golem", 3, 3, keywords("first_strike"))
		g.AttackingTarget = seatID(0).String()
		board = append(board, g)
	}
	tracker := creature(cardID(30), 0, "Tireless Tracker", 3, 2)
	board = append(board, tracker)
	board = append(board, manaLands(4, 0, 100)...)
	me := newSeat(0, withLife(21), withHand(sq))
	v := newView([]protocol.PlayerView{me, newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3))},
		withBattlefield(board...), withTurn(29, 1, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, sq.InstanceID, "Cast Selfless Squire"))
}

func TestFlashShieldIsCastAgainstABigHitThatDoesNotKill(t *testing.T) {
	in := zinniaHit(t, "declare_blockers", 2, growingSquire(cardID(20)))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Selfless Squire" {
		t.Errorf("after blocks against 10 on 21: chose %q (%q), want Selfless Squire", got, d.Reason)
	}
	if got := chose(t, in, decide(t, shieldLifeOnly(), in)); got != "Pass priority" {
		t.Errorf("with HoldCommanderShields off chose %q; the test no longer shows the difference", got)
	}
	bigHitsOff := withConfig(func(c *heuristic.Config) { c.FlashShieldPricesBigHits = false })
	if got := chose(t, in, decide(t, bigHitsOff, in)); got != "Pass priority" {
		t.Errorf("with FlashShieldPricesBigHits off chose %q; the switch no longer gates the credit", got)
	}
	// The life alone, without the counters declared, is still worth the
	// cast: 10 of 21.
	plain := zinniaHit(t, "declare_blockers", 2, squire(cardID(20)))
	if got := chose(t, plain, decide(t, heuristic.New(), plain)); got != "Cast Selfless Squire" {
		t.Errorf("without GrowsFromPreventedDamage chose %q, want Selfless Squire", got)
	}
}

// A hit under the shield's mana value keeps the hold, and so does any
// window before blocks are known.
func TestFlashShieldKeepsItsHoldOnASmallHit(t *testing.T) {
	small := zinniaHit(t, "declare_blockers", 1, growingSquire(cardID(20)))
	small.View.Battlefield.Cards[0].AttackingTarget = "" // Golem's 3 alone
	if d := decide(t, heuristic.New(), small); chose(t, small, d) != "Pass priority" {
		t.Errorf("against a Golem's 3 with a 4-mana Squire: chose %q (%q), want the hold", chose(t, small, d), d.Reason)
	}
	four := zinniaHit(t, "declare_blockers", 0, growingSquire(cardID(20)))
	if d := decide(t, heuristic.New(), four); chose(t, four, d) != "Cast Selfless Squire" {
		t.Errorf("against Zinnia's 4 with a 4-mana Squire: chose %q (%q), want the Squire", chose(t, four, d), d.Reason)
	}
	early := zinniaHit(t, "declare_attackers", 2, growingSquire(cardID(20)))
	if d := decide(t, heuristic.New(), early); chose(t, early, d) != "Pass priority" {
		t.Errorf("before blocks chose %q (%q), want the hold: the Tracker may still block", chose(t, early, d), d.Reason)
	}
}
