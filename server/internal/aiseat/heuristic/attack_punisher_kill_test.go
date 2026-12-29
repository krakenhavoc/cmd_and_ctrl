package heuristic_test

import (
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_punisher_kill_test.go pins #6922's done-when item 2: the
// all-in kill is made with attackers that stay under an opponent's
// Aurelia threshold when such a kill exists.

// declareUntilPass runs the bot's attack declarations on board one at a
// time, as the engine offers them: every attacker not yet declared at
// every opponent in seats, then a pass. It returns the attackers sent,
// by seat, and the reasons.
func declareUntilPass(t *testing.T, pol *heuristic.Policy, seats []protocol.PlayerView, board []protocol.CardView, mine []string, opps []int) (map[int][]string, []string) {
	t.Helper()
	board = append([]protocol.CardView(nil), board...)
	sent := map[int][]string{}
	var reasons []string
	for range mine {
		moves := []legal.Move{passMove(0)}
		for _, id := range mine {
			for i := range board {
				if board[i].InstanceID == id && board[i].AttackingTarget == "" {
					for _, o := range opps {
						moves = append(moves, attackMove(t, 0, id, o))
					}
				}
			}
		}
		if len(moves) == 1 {
			break
		}
		v := newView(seats, withBattlefield(board...), withTurn(7, 0, "declare_attackers"))
		i, why := decideOn(t, pol, v, moves...)
		reasons = append(reasons, why)
		if i == 0 {
			break
		}
		var p struct{ Attacker, Target string }
		if err := json.Unmarshal(moves[i].Params, &p); err != nil {
			t.Fatal(err)
		}
		for j := range board {
			if board[j].InstanceID == p.Attacker {
				for _, o := range opps {
					if seatID(o).String() == p.Target {
						attacking(o)(&board[j])
						tapped()(&board[j])
						sent[o] = append(sent[o], board[j].Name)
					}
				}
			}
		}
	}
	return sent, reasons
}

func tappedCard(c protocol.CardView) protocol.CardView {
	tapped()(&c)
	return c
}

func noPunisherKill() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PunisherKill = false
	// PushReadsPunisherGain (push_punisher_gain.go) would end a push
	// whose order has already lost the kill under Aurelia's threshold.
	cfg.PushReadsPunisherGain = false
	return heuristic.NewWithConfig(cfg)
}

// TestKillUnderAureliasThreshold: seat 1 on 9 life with one 2/2
// blocker and a tapped Aurelia. The bot has a 1/1 and four 3/3s. Four
// 3/3s kill (the blocker meets one); the 1/1 joining first makes a
// five-attacker swing that sets off Aurelia: 3 damage to the bot and
// to seat 2, and 3 life and a card to seat 1, whose 12 life the swing
// no longer kills. The kill is made with four.
func TestKillUnderAureliasThreshold(t *testing.T) {
	board := []protocol.CardView{
		tappedCard(aurelia(cardID(30), 1)),
		creature(cardID(31), 1, "Grizzly Bears", 2, 2),
		creature(cardID(10), 0, "Goblin", 1, 1),
	}
	mine := []string{cardID(10)}
	for i := 0; i < 4; i++ {
		board = append(board, creature(cardID(11+i), 0, "Centaur", 3, 3))
		mine = append(mine, cardID(11+i))
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(9)), newSeat(2, withLife(30))}
	sent, why := declareUntilPass(t, heuristic.New(), seats, board, mine, []int{1, 2})
	if n := len(sent[1]) + len(sent[2]); n >= 5 || len(sent[1]) < 4 {
		t.Errorf("sent %v; want the four Centaurs at seat 1 and no fifth attacker (%q)", sent, why)
	}
	off, offWhy := declareUntilPass(t, noPunisherKill(), seats, board, mine, []int{1, 2})
	if len(off[1])+len(off[2]) < 5 {
		t.Logf("back-out sent %v (%q)", off, offWhy)
		t.Errorf("back-out: with PunisherKill off the bot should still make the five-attacker kill, as before")
	}
}
