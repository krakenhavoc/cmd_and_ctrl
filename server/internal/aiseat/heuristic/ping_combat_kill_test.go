package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ping_combat_kill_test.go — judged165 (#10437): after blocks, the ping
// kill reads what the attack really deals the seat, and pings only for
// what it leaves.

// pingAfterBlocks is the bot's declare-blockers window in its own combat
// at seat 1 on life: three unblocked attackers with 19 power between
// them, extra attackers and blockers, and a Ballista with three counters
// kept home.
func pingAfterBlocks(t *testing.T, life int, extra ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	at := seatID(1).String()
	var board []protocol.CardView
	for i, p := range []int{6, 6, 7} {
		c := creature(cardID(10+i), 0, "Beast", p, p)
		c.AttackingTarget, c.Tapped = at, true
		board = append(board, c)
	}
	board = append(board, ballista(cardID(1), 3))
	board = append(board, extra...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(life)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "declare_blockers"))
	moves := []legal.Move{passMove(0),
		pingMove(t, cardID(1), 1, 1, "Walking Ballista: ping heuristic1"),
		pingMove(t, cardID(1), 1, 2, "Walking Ballista: ping heuristic2"),
	}
	return v, moves
}

// pingAttacker is a tapped creature of the bot's attacking seat 1.
func pingAttacker(id, name string, p int, opts ...cardOpt) protocol.CardView {
	c := creature(id, 0, name, p, p, opts...)
	c.AttackingTarget, c.Tapped = seatID(1).String(), true
	return c
}

// pingBlocker is seat 1's creature blocking the attacker id.
func pingBlocker(id, name string, p, tough int, blocks string, opts ...cardOpt) protocol.CardView {
	c := creature(id, 1, name, p, tough, opts...)
	c.BlockingTarget = blocks
	return c
}

// The swing alone takes the seat's last life: the counters stay on the
// Ballista. On one more life than the swing, the pings finish it.
func TestPingKillLeavesASeatTheAttackKills(t *testing.T) {
	v, moves := pingAfterBlocks(t, 17)
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "ping kill") {
		t.Fatalf("on 17 against 19 unblocked: chose %q (%s), want no ping", moves[i].Label, why)
	}
	v, moves = pingAfterBlocks(t, 21)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 || !strings.Contains(why, "ping kill") {
		t.Fatalf("on 21 against 19 unblocked and 3 pings: chose %q (%s), want the ping", moves[i].Label, why)
	}
}

// A blocked trampler counts only what tramples over its blocker: a 5/5
// blocked by a 6/6 sends nothing, so on 24 the seat is 5 out of reach of
// three pings. Blocked by a 2/2 it sends 3, and the pings finish it.
func TestPingKillCountsTrampleOverTheBlocker(t *testing.T) {
	wurm := pingAttacker(cardID(20), "Wurm", 5, keywords("trample"))
	v, moves := pingAfterBlocks(t, 24, wurm, pingBlocker(cardID(30), "Angel", 6, 6, cardID(20)))
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "ping kill") {
		t.Fatalf("trampler held by a 6/6: chose %q (%s), want no ping", moves[i].Label, why)
	}
	v, moves = pingAfterBlocks(t, 25, wurm, pingBlocker(cardID(30), "Bear", 2, 2, cardID(20)))
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 || !strings.Contains(why, "ping kill") {
		t.Fatalf("trampler over a 2/2 (19 + 3 + 3 pings at 25): chose %q (%s), want the ping", moves[i].Label, why)
	}
}

// The seed 16530000 window: Atraxa, a 6/6 with lifelink, blocks one
// attacker and gains its seat 6 as the rest connect. On 22 against 19 the
// seat ends on 9, not 3, so three pings do not kill it. Without the
// lifelink they do.
func TestPingKillCountsALifelinkBlocker(t *testing.T) {
	ogre := pingAttacker(cardID(20), "Ogre", 4)
	v, moves := pingAfterBlocks(t, 22, ogre, pingBlocker(cardID(30), "Atraxa, Praetors' Voice", 6, 6, cardID(20), keywords("lifelink")))
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "ping kill") {
		t.Fatalf("lifelink blocker: chose %q (%s), want no ping", moves[i].Label, why)
	}
	v, moves = pingAfterBlocks(t, 22, ogre, pingBlocker(cardID(30), "Angel", 6, 6, cardID(20)))
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 || !strings.Contains(why, "ping kill") {
		t.Fatalf("blocker without lifelink: chose %q (%s), want the ping", moves[i].Label, why)
	}
	cfg := heuristic.DefaultConfig()
	cfg.LifelinkBlocks = false
	v, moves = pingAfterBlocks(t, 22, ogre, pingBlocker(cardID(30), "Atraxa, Praetors' Voice", 6, 6, cardID(20), keywords("lifelink")))
	if i, why := decideOn(t, heuristic.NewWithConfig(cfg), v, moves...); i != 1 || !strings.Contains(why, "ping kill") {
		t.Fatalf("LifelinkBlocks off: chose %q (%s), want the ping as before", moves[i].Label, why)
	}
}
