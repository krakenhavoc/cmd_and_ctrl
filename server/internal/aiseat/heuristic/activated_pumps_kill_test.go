package heuristic_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activated_pumps_kill_test.go pins #7058's Config.ActivatedPumpsInKill
// (activated_pumps_kill.go): the all-in kill check counts the bot's own
// activated team pump, as many times as its open mana pays for it.

// pumpKillBoard is curated deal 52010 A, turn 33, at a readable size:
// the bot's Purphoros with six untapped Mountains (two {2}{R} pumps), a
// 5/5 and three 3/3s, no blockers anywhere. Seat 1 is on 7 and seat 2
// on 14. Unpumped the team has 14 power, enough for one seat; pumped
// twice the 5/5 alone kills seat 1 and the 3/3s kill seat 2.
func pumpKillBoard(src string) []protocol.CardView {
	return teamPumpBoard(src,
		creature(cardID(10), 0, "Striker", 5, 5),
		creature(cardID(11), 0, "Raider A", 3, 3),
		creature(cardID(12), 0, "Raider B", 3, 3),
		creature(cardID(13), 0, "Raider C", 3, 3))
}

// declareAll runs the bot's declare-attackers step to its pass, putting
// each attack it picks on the board, and returns the board's damage at
// each defender with the given pumps added to every attacker.
func declareAll(t *testing.T, pol *heuristic.Policy, board []protocol.CardView, lives []int, pumps int) map[int]int {
	t.Helper()
	board = append([]protocol.CardView(nil), board...)
	seats := make([]protocol.PlayerView, len(lives))
	for i, l := range lives {
		seats[i] = newSeat(i, withLife(l))
	}
	for range 8 {
		v := newView(seats, withBattlefield(board...), withTurn(33, 0, "declare_attackers"))
		moves := []legal.Move{passMove(0)}
		for _, c := range board {
			if c.Controller != seatID(0).String() || c.AttackingTarget != "" || c.Power == 0 {
				continue
			}
			for s := 1; s < len(lives); s++ {
				moves = append(moves, attackMove(t, 0, c.InstanceID, s))
			}
		}
		in := input(0, v, moves...)
		d := decide(t, pol, in)
		if d.Index == 0 || d.Index < 0 {
			break
		}
		m := moves[d.Index]
		ap := map[string]string{}
		if err := json.Unmarshal(m.Params, &ap); err != nil {
			t.Fatal(err)
		}
		for i := range board {
			if board[i].InstanceID == ap["attacker"] {
				board[i].AttackingTarget, board[i].Tapped = ap["target"], true
			}
		}
		t.Logf("%s (%s)", m.Label, d.Reason)
	}
	out := map[int]int{}
	for _, c := range board {
		for s := 1; s < len(lives); s++ {
			if c.AttackingTarget == seatID(s).String() {
				out[s] += c.Power + pumps
			}
		}
	}
	return out
}

// TestActivatedPumpsSplitTheSwingForTwoKills: with the switch on the bot
// sends the 5/5 at seat 1 and the 3/3s at seat 2, and the two pumps it
// can pay for kill both. Off, it reads 14 power, sends enough at seat 1
// to kill it unpumped and leaves seat 2 alive.
func TestActivatedPumpsSplitTheSwingForTwoKills(t *testing.T) {
	src := cardID(1)
	lives := []int{20, 7, 14}
	on := declareAll(t, heuristic.New(), pumpKillBoard(src), lives, 2)
	if on[1] < 7 || on[2] < 14 {
		t.Errorf("switch on: damage with both pumps %v, want seat 1 ≥ 7 and seat 2 ≥ 14", on)
	}
	cfg := heuristic.DefaultConfig()
	cfg.ActivatedPumpsInKill = false
	off := declareAll(t, heuristic.NewWithConfig(cfg), pumpKillBoard(src), lives, 2)
	if off[1] >= 7 && off[2] >= 14 {
		t.Errorf("switch off: damage %v kills both seats; the test no longer shows #7058", off)
	}
}

// TestActivatedPumpsNeedTheMana: the same board with three Mountains
// tapped pays for one pump only, which kills neither seat a second time:
// the 5/5 pumped once is 6 into seat 1's 7. The bot counts the one pump
// it can pay for and still kills one seat.
func TestActivatedPumpsNeedTheMana(t *testing.T) {
	src := cardID(1)
	board := pumpKillBoard(src)
	n := 0
	for i := range board {
		if strings.Contains(board[i].TypeLine, "Land") && n < 3 {
			board[i].Tapped = true
			n++
		}
	}
	got := declareAll(t, heuristic.New(), board, []int{20, 7, 14}, 1)
	if got[1] < 7 && got[2] < 14 {
		t.Errorf("one pump: damage %v, want one kill", got)
	}
}

// TestActivatedPumpsArePaidBeforeDamage: the split above, in the
// declare-blockers step with no blocks. The kill counted the pumps, so
// the bot pays for them now, before damage, once and again.
func TestActivatedPumpsArePaidBeforeDamage(t *testing.T) {
	src := cardID(1)
	board := teamPumpBoard(src,
		creature(cardID(10), 0, "Striker", 5, 5, attacking(1), tapped()),
		creature(cardID(11), 0, "Raider A", 3, 3, attacking(2), tapped()),
		creature(cardID(12), 0, "Raider B", 3, 3, attacking(2), tapped()),
		creature(cardID(13), 0, "Raider C", 3, 3, attacking(2), tapped()))
	seats := []protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(7)), newSeat(2, withLife(14))}
	v := newView(seats, withBattlefield(board...), withTurn(33, 0, "declare_blockers"))
	if i, why := decideOn(t, heuristic.New(), v, passMove(0), purphorosPump(t, src)); i != 1 {
		t.Fatalf("first pump: picked %d (%s), want the pump", i, why)
	}
	// After one pump: the creatures show +1/+0 and three Mountains are tapped.
	for i := range board {
		switch {
		case strings.Contains(board[i].TypeLine, "Land") && i < 3:
			board[i].Tapped = true
		case board[i].AttackingTarget != "":
			board[i].Power++
		}
	}
	v = newView(seats, withBattlefield(board...), withTurn(33, 0, "declare_blockers"))
	if i, why := decideOn(t, heuristic.New(), v, passMove(0), purphorosPump(t, src)); i != 1 {
		t.Fatalf("second pump: picked %d (%s), want the pump", i, why)
	}
}
