package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_push_test.go pins #3615's Config.TrimLethalPush
// (lethal_push.go): an all-in swing goes at one seat and stops once the
// attackers already declared kill it.

func trimPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.TrimLethalPush = on
	return heuristic.NewWithConfig(cfg)
}

// TestTrimLethalPushKeepsTheOgreHome is the curated-deck log's board at
// a readable size. Two Drakes already attack seat 1, on 6 with only
// ground blockers, so they kill it whatever seat 1 does. The bot is on
// 8, and seat 2's Wurms swing next. The Ogre adds nothing to the kill:
// with the trim it stays home as the reserve; without it the Ogre is
// "all-in for the kill" too.
func TestTrimLethalPushKeepsTheOgreHome(t *testing.T) {
	flier := keywords("flying")
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(8)), newSeat(1, withLife(6)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(
			creature(cardID(10), 0, "Drake", 3, 3, flier, attacking(1), tapped()),
			creature(cardID(11), 0, "Drake", 3, 3, flier, attacking(1), tapped()),
			creature(cardID(12), 0, "Ogre", 5, 5),
			creature(cardID(20), 1, "Soldier", 1, 1),
			creature(cardID(21), 1, "Soldier", 1, 1),
			creature(cardID(30), 2, "Wurm", 6, 6),
			creature(cardID(31), 2, "Wurm", 6, 6),
		),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0),
		attackMove(t, 0, cardID(12), 1), attackMove(t, 0, cardID(12), 2), attackMove(t, 0, cardID(12), 3),
	)
	off := decide(t, trimPolicy(false), in)
	if !strings.Contains(off.Reason, "all-in for the kill") {
		t.Fatalf("knob off: chose %q (%s); want the Ogre all-in at seat 1, the old price", chose(t, in, off), off.Reason)
	}
	on := decide(t, trimPolicy(true), in)
	if got := chose(t, in, on); got != "Pass priority" {
		t.Fatalf("knob on: chose %q (%s); the Drakes already kill seat 1, so the Ogre should stay home", got, on.Reason)
	}
}

// TestTrimLethalPushTakesTheCheaperKill: seats 1 and 2 are both on 6
// with no blockers, and one Bear already attacks seat 2. Each seat dies
// to the Bears the bot has left, so both were offered the all-in bonus,
// and the next Bear went at seat 1, the bigger threat (its tapped
// Dragon): three Bears kill it and the one at seat 2 was wasted. With
// the trim the push keeps seat 2, which two more Bears finish, and the
// third is left for a second kill or the reserve.
func TestTrimLethalPushTakesTheCheaperKill(t *testing.T) {
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(6)), newSeat(2, withLife(6)), newSeat(3, withLife(30))},
		withBattlefield(
			creature(cardID(10), 0, "Bear", 2, 2, attacking(2), tapped()),
			creature(cardID(11), 0, "Bear", 2, 2),
			creature(cardID(12), 0, "Bear", 2, 2),
			creature(cardID(13), 0, "Bear", 2, 2),
			creature(cardID(20), 1, "Dragon", 6, 6, tapped()),
		),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0),
		attackMove(t, 0, cardID(11), 1), attackMove(t, 0, cardID(11), 2),
		attackMove(t, 0, cardID(12), 1), attackMove(t, 0, cardID(12), 2),
		attackMove(t, 0, cardID(13), 1), attackMove(t, 0, cardID(13), 2),
	)
	atSeat := func(label string, seat string) bool { return strings.HasPrefix(label, "Attack "+seat+" ") }
	off := decide(t, trimPolicy(false), in)
	if got := chose(t, in, off); !atSeat(got, "Seat1") {
		t.Fatalf("knob off: chose %q (%s); want the old split, a Bear at seat 1", got, off.Reason)
	}
	on := decide(t, trimPolicy(true), in)
	got := chose(t, in, on)
	if !atSeat(got, "Seat2") || !strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on: chose %q (%s); want the all-in at seat 2, the cheaper kill", got, on.Reason)
	}
}
