package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lifelink_blocks_test.go pins #6727's Config.LifelinkBlocks
// (lifelink_blocks.go): a seat's lifelink blockers gain life, so a swing
// that only matches the seat's life does not kill it.

func lifelinkPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.LifelinkBlocks = on
	return heuristic.NewWithConfig(cfg)
}

// TestLifelinkBlockerKeepsTheTrimSending is B seed 7104, round 8, at a
// readable size. Three 2/2s already attack seat 1, on 2 life, which has
// two untapped blockers: Teval (6/6, flying, lifelink) and Atarka. One
// 2/2 gets past them, which reads as a kill, so the trim stopped and
// the bot passed with more 2/2s at home. Teval's block gains 6, and the
// seat lived. With the gain counted, the next 2/2 goes at seat 1 too.
func TestLifelinkBlockerKeepsTheTrimSending(t *testing.T) {
	ll := keywords("flying", "lifelink")
	cards := []protocol.CardView{
		creature(cardID(10), 0, "Human", 2, 2, attacking(1), tapped()),
		creature(cardID(11), 0, "Human", 2, 2, attacking(1), tapped()),
		creature(cardID(12), 0, "Human", 2, 2, attacking(1), tapped()),
		creature(cardID(20), 1, "Teval", 6, 6, ll),
		creature(cardID(21), 1, "Atarka", 8, 8),
	}
	for i := 13; i < 20; i++ {
		cards = append(cards, creature(cardID(i), 0, "Human", 2, 2))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(40)), newSeat(1, withLife(2)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(cards...),
		withTurn(20, 0, "declare_attackers"),
	)
	ms := []legal.Move{passMove(0)}
	for i := 13; i < 20; i++ {
		ms = append(ms, attackMove(t, 0, cardID(i), 1))
	}
	in := input(0, v, ms...)
	if got := chose(t, in, decide(t, lifelinkPolicy(false), in)); got != "Pass priority" {
		t.Fatalf("knob off: chose %q; want the old pass, the trim reading one 2/2 past two blockers as the kill", got)
	}
	on := decide(t, lifelinkPolicy(true), in)
	if got := chose(t, in, on); !strings.HasPrefix(got, "Attack Seat1 ") || !strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on: chose %q (%s); want another 2/2 all-in at seat 1, past Teval's 6 life", got, on.Reason)
	}
}

// TestLifelinkBlockerIsNoKill: seat 1 is on 4 with one 3/3 lifelink
// blocker, and the bot's three 2/2s get 4 past it. That reads as a
// kill, but the block gains 3 and the seat ends on 3: with the gain
// counted, it is no all-in.
func TestLifelinkBlockerIsNoKill(t *testing.T) {
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(40)), newSeat(1, withLife(4)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(
			creature(cardID(10), 0, "Bear", 2, 2),
			creature(cardID(11), 0, "Bear", 2, 2),
			creature(cardID(12), 0, "Bear", 2, 2),
			creature(cardID(20), 1, "Vampire", 3, 3, keywords("lifelink")),
		),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0),
		attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(11), 1), attackMove(t, 0, cardID(12), 1),
	)
	if off := decide(t, lifelinkPolicy(false), in); !strings.Contains(off.Reason, "all-in for the kill") {
		t.Fatalf("knob off: %q (%s); want the old all-in", chose(t, in, off), off.Reason)
	}
	if on := decide(t, lifelinkPolicy(true), in); strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on: %q (%s); the lifelink block keeps seat 1 alive, so no all-in", chose(t, in, on), on.Reason)
	}
}

// TestLifelinkBlockerBreaksTheKillSearch: seat 1 is on 6 with one 2/2
// lifelink blocker, and the bot has three 2/2s and Lightning Strike. Two
// 2/2s get past the blocker: 4 and the Strike's 3 is 7, a line. But the
// block gains 2, so the seat ends on 1: with the gain counted the kill
// search casts nothing for it.
func TestLifelinkBlockerBreaksTheKillSearch(t *testing.T) {
	strike := lightningStrike(cardID(3))
	board := append(mountains(4, 40),
		creature(cardID(10), 0, "Bear", 2, 2),
		creature(cardID(11), 0, "Bear", 2, 2),
		creature(cardID(12), 0, "Bear", 2, 2),
		creature(cardID(20), 1, "Vampire", 2, 2, keywords("lifelink")),
	)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(strike)), newSeat(1, withLife(6)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(3), "Cast Lightning Strike targeting Seat1", playerTarget(1))}
	if _, why := decideOn(t, lifelinkPolicy(false), v, moves...); !strings.Contains(why, "lethal line") {
		t.Fatalf("knob off: %s; want the old line, 4 through and the Strike's 3", why)
	}
	if _, why := decideOn(t, lifelinkPolicy(true), v, moves...); strings.Contains(why, "lethal line") {
		t.Fatalf("knob on: %s; the lifelink block keeps seat 1 on 1, so no line", why)
	}
}
