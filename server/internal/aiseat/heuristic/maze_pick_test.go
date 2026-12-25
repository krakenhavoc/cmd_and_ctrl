package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// maze_pick_test.go — #8255: Maze of Ith spent on an opponent's attacker
// aimed at another seat. bot124, seed 12400001 round 8: seat 1 Mazed
// Creeping Bloodsucker, which was attacking seat 2 on 11 life (+7.86).

// mazeLabel7 is Maze of Ith's catalog label (cards/lu/maze_of_ith.go).
const mazeLabel7 = "{T}: Untap target attacking creature. Prevent all combat damage that would be dealt to and dealt by that creature this turn."

// mazeRank prices seat 0's Maze of Ith at a 5/5 of seat 1's in seat 1's
// declare-attackers step, attacking `at` (a seat id or a permanent id),
// with `board` beside it.
func mazeRank(t *testing.T, cfg heuristic.Config, at string, board ...protocol.CardView) float64 {
	t.Helper()
	maze := land(cardID(1), 0)
	maze.Name, maze.TypeLine, maze.ManaAbilities = "Maze of Ith", "Land", nil
	maze.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: mazeLabel7, TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"prevent"}, ShieldsAttacker: true}}}
	atk := creature(cardID(2), 1, "Creeping Bloodsucker", 5, 5)
	atk.Tapped, atk.AttackingTarget = true, at
	atk.AttackingTargetKind = "player"
	if at != seatID(0).String() && at != seatID(2).String() {
		atk.AttackingTargetKind = "planeswalker"
	}
	bf := append([]protocol.CardView{maze, atk}, board...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2, withLife(11)), newSeat(3)},
		withBattlefield(bf...), withTurn(8, 1, "declare_attackers"))
	v.Turn.PriorityHolder = 0
	m := activateMove(t, 0, maze.InstanceID, "Maze of Ith: "+mazeLabel7, nil, map[string]string{"kind": "card", "id": atk.InstanceID})
	in := input(0, v, passMove(0), m)
	for _, c := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		if c.Index == 1 {
			return c.Value
		}
	}
	t.Fatal("the Maze was not ranked")
	return 0
}

func TestMazeOnlyAtAnAttackerAimedAtMe(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.MazeAimsAtMe = false
	bar := on.PassThreshold
	elsewhere := seatID(2).String()
	if v := mazeRank(t, off, elsewhere); v <= bar {
		t.Fatalf("back-out: the Maze at an attacker aimed at seat 2 is %.2f; want it to reproduce the pick above %.2f", v, bar)
	}
	if v := mazeRank(t, on, elsewhere); v > bar {
		t.Errorf("the Maze at an attacker aimed at seat 2 is %.2f; want it under %.2f", v, bar)
	}
	// Aimed at the bot, or at its planeswalker, the pick keeps its price.
	if a, b := mazeRank(t, on, seatID(0).String()), mazeRank(t, off, seatID(0).String()); a != b || a <= bar {
		t.Errorf("the Maze at an attacker aimed at me: %.2f on, %.2f off; want the same, above %.2f", a, b, bar)
	}
	walker := creature(cardID(3), 0, "Lord Windgrace", 0, 0)
	walker.TypeLine, walker.Counters = "Legendary Planeswalker — Windgrace", map[string]int{"loyalty": 5}
	if a, b := mazeRank(t, on, walker.InstanceID, walker), mazeRank(t, off, walker.InstanceID, walker); a != b {
		t.Errorf("the Maze at an attacker aimed at my planeswalker: %.2f on, %.2f off; want the same", a, b)
	}
	// Aimed at another seat's planeswalker, it gives the bot nothing.
	theirs := creature(cardID(4), 2, "Their Walker", 0, 0)
	theirs.TypeLine, theirs.Counters = "Legendary Planeswalker — Someone", map[string]int{"loyalty": 5}
	if v := mazeRank(t, on, theirs.InstanceID, theirs); v > bar {
		t.Errorf("the Maze at an attacker aimed at seat 2's planeswalker is %.2f; want it under %.2f", v, bar)
	}
}
