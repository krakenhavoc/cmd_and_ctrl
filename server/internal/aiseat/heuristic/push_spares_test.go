package heuristic_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// push_spares_test.go — #8733 (Config.PushSparesHome): a creature with a
// {T} ability that the all-in kill doesn't need stays home.

func sparesAttack() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PushSparesHome = false
	return heuristic.NewWithConfig(cfg)
}

// spareBoard is the bot's Llanowar Elves listed first, so it wins a tie,
// beside three 4/4 Ogres, at seat 1 on `life` behind one 2/2 Wall. Seat 2,
// on 40 with a 3/3, is the crack-back.
func spareBoard(life int) ([]protocol.CardView, []int) {
	board := []protocol.CardView{
		manaDork(cardID(1), "Llanowar Elves", 1, 1, "{G}"),
		creature(cardID(2), 0, "Ogre", 4, 4),
		creature(cardID(3), 0, "Ogre", 4, 4),
		creature(cardID(4), 0, "Ogre", 4, 4),
		creature(cardID(20), 1, "Wall", 2, 2),
		creature(cardID(30), 2, "Centaur", 3, 3),
	}
	return board, []int{30, life, 40}
}

// declareSwing runs the bot's declare-attackers step to its pass and
// returns each attacker's target seat and the reasons given.
func declareSwing(t *testing.T, pol *heuristic.Policy, board []protocol.CardView, lives []int) (map[string]int, []string) {
	t.Helper()
	board = append([]protocol.CardView(nil), board...)
	seats := make([]protocol.PlayerView, len(lives))
	for i, l := range lives {
		seats[i] = newSeat(i, withLife(l))
	}
	sent := map[string]int{}
	var reasons []string
	for range 8 {
		v := newView(seats, withBattlefield(board...), withTurn(9, 0, "declare_attackers"))
		moves := []legal.Move{passMove(0)}
		for _, c := range board {
			if c.Controller != seatID(0).String() || c.AttackingTarget != "" {
				continue
			}
			for s := 1; s < len(lives); s++ {
				moves = append(moves, attackMove(t, 0, c.InstanceID, s))
			}
		}
		d := decide(t, pol, input(0, v, moves...))
		if d.Index <= 0 {
			break
		}
		ap := map[string]string{}
		if err := json.Unmarshal(moves[d.Index].Params, &ap); err != nil {
			t.Fatal(err)
		}
		for i := range board {
			if board[i].InstanceID == ap["attacker"] {
				board[i].AttackingTarget, board[i].Tapped = ap["target"], true
				for s := 1; s < len(lives); s++ {
					if ap["target"] == seatID(s).String() {
						sent[ap["attacker"]] = s
					}
				}
			}
		}
		reasons = append(reasons, moves[d.Index].Label+" ("+d.Reason+")")
	}
	return sent, reasons
}

// The kill holds without the Elves: three Ogres into one Wall put 8 past
// it at a seat on 5. The Elves stay home, and the Ogres still kill. With
// the switch off the Elves go first, at +25.00 for nothing.
func TestPushKeepsAManaCreatureTheKillDoesNotNeed(t *testing.T) {
	board, lives := spareBoard(5)
	elves := cardID(1)
	sent, reasons := declareSwing(t, heuristic.New(), board, lives)
	if _, ok := sent[elves]; ok {
		t.Errorf("sent the Elves into a kill that holds without them: %v", reasons)
	}
	dmg := 0
	for id, s := range sent {
		if s == 1 && id != elves {
			dmg += 4
		}
	}
	if dmg-4 < 5 {
		t.Errorf("the Ogres at seat 1 deal %d less one block, want the kill (5): %v", dmg, reasons)
	}
	offSent, offReasons := declareSwing(t, sparesAttack(), board, lives)
	if offSent[elves] != 1 {
		t.Fatalf("switch off: the Elves stayed home, so the test shows nothing: %v", offReasons)
	}
	// The score itself moves with other attack terms (develop's attack
	// changes took it from +25.00 to +24.95), so read the reason, not the
	// number.
	if !strings.Contains(strings.Join(offReasons, "|"), elves+" (attack: all-in for the kill (+") {
		t.Errorf("switch off: want the Elves sent all-in for the kill, got %v", offReasons)
	}
}

// The kill needs the Elves: at a seat on 9 the three Ogres put 8 past the
// Wall, and the Elves' point is the ninth. They go.
func TestPushSendsAManaCreatureTheKillNeeds(t *testing.T) {
	board, lives := spareBoard(9)
	sent, reasons := declareSwing(t, heuristic.New(), board, lives)
	if sent[cardID(1)] != 1 {
		t.Errorf("kept the Elves home though the kill needs their point: %v", reasons)
	}
	ogres := 0
	for _, id := range []string{cardID(2), cardID(3), cardID(4)} {
		if sent[id] == 1 {
			ogres++
		}
	}
	if ogres != 3 {
		t.Errorf("sent %d Ogres at seat 1, want all three: %v", ogres, reasons)
	}
}

// Two mana creatures where the kill needs one of them: exactly one stays
// home. At a seat on 10, three Ogres put 8 past the Wall, and two 1/1
// Elves make 10.
func TestPushKeepsOneOfTwoManaCreatures(t *testing.T) {
	board, _ := spareBoard(10)
	board = append(board, manaDork(cardID(5), "Elvish Mystic", 1, 1, "{G}"))
	sent, reasons := declareSwing(t, heuristic.New(), board, []int{30, 10, 40})
	n := 0
	for _, id := range []string{cardID(1), cardID(5)} {
		if sent[id] == 1 {
			n++
		}
	}
	if n != 2 {
		t.Errorf("sent %d of the two Elves, want both (8 + 2 = 10): %v", n, reasons)
	}
	sent, reasons = declareSwing(t, heuristic.New(), board, []int{30, 9, 40})
	n = 0
	for _, id := range []string{cardID(1), cardID(5)} {
		if sent[id] == 1 {
			n++
		}
	}
	if n != 1 {
		t.Errorf("at a seat on 9 sent %d of the two Elves, want one (8 + 1 = 9): %v", n, reasons)
	}
}
