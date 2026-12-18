package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_margin_test.go is #6970's Config.MarginAtAnswerableKill: a swing
// that already kills one seat keeps its spare attackers on it while its
// defender can still answer the kill.

func killMarginPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.MarginAtAnswerableKill = on
	return heuristic.NewWithConfig(cfg)
}

// killMarginTable is game b42e93c8's turn 20 at a readable size: a Lyra
// and a Pridemate already attack seat 1, on 8 with no blockers, which is
// exactly lethal. A Human token is left; seat 3, on 30, has no
// blockers either. defender sets seat 1's open mana and hand.
func killMarginTable(t *testing.T, openMana bool, hand int) (string, string, string) {
	t.Helper()
	flier := keywords("flying")
	bf := []protocol.CardView{
		creature(cardID(10), 0, "Lyra", 5, 5, flier, attacking(1), tapped()),
		creature(cardID(11), 0, "Pridemate", 3, 3, attacking(1), tapped()),
		creature(cardID(12), 0, "Human", 1, 1, func(c *protocol.CardView) { c.IsToken = true }),
	}
	if openMana {
		bf = append(bf, manaLands(3, 1, 100)...)
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(8), withHandCount(hand)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(bf...),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0),
		attackMove(t, 0, cardID(12), 1), attackMove(t, 0, cardID(12), 2), attackMove(t, 0, cardID(12), 3),
	)
	on := decide(t, killMarginPolicy(true), in)
	off := decide(t, killMarginPolicy(false), in)
	return chose(t, in, on), on.Reason, chose(t, in, off)
}

func TestTheSpareAttackerJoinsAKillTheDefenderCanAnswer(t *testing.T) {
	on, why, off := killMarginTable(t, true, 3)
	if !strings.HasPrefix(on, "Attack Seat1 ") {
		t.Errorf("the heuristic chose %q (%s); want the Human at seat 1, margin for its open mana", on, why)
	}
	if strings.HasPrefix(off, "Attack Seat1 ") {
		t.Errorf("with MarginAtAnswerableKill off the heuristic chose %q; the test no longer shows the difference", off)
	}
}

// No open mana, or no card in hand: nothing can answer the kill, and the
// Human is priced on its own, as before.
func TestTheSpareAttackerIsFreeWhenTheKillCannotBeAnswered(t *testing.T) {
	for _, tc := range []struct {
		name     string
		openMana bool
		hand     int
	}{
		{"tapped out", false, 3},
		{"empty-handed", true, 0},
	} {
		on, _, off := killMarginTable(t, tc.openMana, tc.hand)
		if on != off {
			t.Errorf("%s: the heuristic chose %q, want the old choice %q", tc.name, on, off)
		}
	}
}
