package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_ping_test.go is #7362: a Walking Ballista's counters fired at a
// player they cannot kill trade the whole creature for damage that kills
// no one.

func pingsAtPlayersOnly() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PingPlayersOnlyToKill = false
	return heuristic.NewWithConfig(cfg)
}

// idleBallistaBoard is seat me's Ballista with n counters and its moves:
// pass and a ping at each other seat.
func idleBallistaBoard(t *testing.T, me, n int, lives []int, turn int, step string) (protocol.GameView, []legal.Move) {
	t.Helper()
	b := ballista(cardID(1), n)
	b.Controller, b.Owner = seatID(me).String(), seatID(me).String()
	var seats []protocol.PlayerView
	for i, l := range lives {
		seats = append(seats, newSeat(i, withLife(l)))
	}
	v := newView(seats, withBattlefield(b), withTurn(turn, me, step))
	v.Turn.PriorityHolder = me
	moves := []legal.Move{passMove(me)}
	for s := range lives {
		if s == me {
			continue
		}
		m := activateMove(t, me, cardID(1), fmt.Sprintf("Walking Ballista: ping Seat%d", s), counterCost(cardID(1), "+1/+1", 1))
		m.Params = mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 1,
			"targets": []map[string]string{{"kind": "player", "id": seatID(s).String()}}})
		moves = append(moves, m)
	}
	return v, moves
}

// The issue's two boards: 937511 B (a 7/7 Ballista after combat damage,
// heuristic2 on 8, the bot on 7) and 937308 B (a 1/1 Ballista in the
// second main phase, heuristic-pinned0 on 9). Neither ping kills, so the
// bot keeps its creature; with the switch off it fires as before.
func TestABallistaKeepsCountersItCannotKillWith(t *testing.T) {
	for _, tc := range []struct {
		name  string
		me, n int
		lives []int
		turn  int
		step  string
	}{
		{"937511 B", 0, 7, []int{7, 30, 8, 30}, 10, "combat_damage"},
		{"937511 B, second main", 0, 1, []int{7, 30, 2, 30}, 10, "postcombat_main"},
		{"937308 B", 3, 1, []int{9, 30, 30, 30}, 7, "postcombat_main"},
	} {
		v, moves := idleBallistaBoard(t, tc.me, tc.n, tc.lives, tc.turn, tc.step)
		in := input(tc.me, v, moves...)
		if d := decide(t, heuristic.New(), in); d.Index != 0 {
			t.Errorf("%s: chose %q (%s), want a pass", tc.name, moves[d.Index].Label, d.Reason)
		}
		if d := decide(t, pingsAtPlayersOnly(), in); d.Index == 0 {
			t.Logf("%s: with the switch off the bot passes too (%s)", tc.name, d.Reason)
		} else {
			t.Logf("%s: with the switch off: %q (%s)", tc.name, moves[d.Index].Label, d.Reason)
		}
	}
}

// A ping that reaches the kill (pingFinish) still goes, and so does a
// ping at a creature: a 1/1 Ballista kills an opponent's 1/1 elf.
func TestABallistaStillPingsForAKillOrAtACreature(t *testing.T) {
	v, moves := idleBallistaBoard(t, 0, 3, []int{20, 30, 3, 30}, 9, "postcombat_main")
	if i, why := decideOn(t, heuristic.New(), v, moves...); moves[i].Kind != legal.KindActivate {
		t.Errorf("seat on 3, three counters: chose %q (%s), want the ping kill", moves[i].Label, why)
	}
	v, moves = idleBallistaBoard(t, 0, 1, []int{20, 30, 30, 30}, 9, "postcombat_main")
	elf := creature(cardID(5), 1, "Llanowar Elves", 1, 1)
	v.Battlefield.Cards = append(v.Battlefield.Cards, elf)
	atElf := activateMove(t, 0, cardID(1), "Walking Ballista: ping Llanowar Elves", counterCost(cardID(1), "+1/+1", 1))
	atElf.Params = mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 1,
		"targets": []map[string]string{{"kind": "card", "id": cardID(5)}}})
	moves = append(moves, atElf)
	on := rankAll(heuristic.DefaultConfig(), input(0, v, moves...))
	cfg := heuristic.DefaultConfig()
	cfg.PingPlayersOnlyToKill = false
	off := rankAll(cfg, input(0, v, moves...))
	last := len(moves) - 1
	if on[last] != off[last] {
		t.Errorf("the ping at the elf is priced %.3f with the switch on, %.3f off: want it unchanged", on[last], off[last])
	}
}
