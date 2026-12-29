package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// push_punisher_gain_test.go pins Config.PushReadsPunisherGain (#3615
// bot315): the all-in kill counts the life the defender's own Aurelia
// gains it when the swing reaches five attackers.

func noPushReadsPunisherGain() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PushReadsPunisherGain = false
	return heuristic.NewWithConfig(cfg)
}

func pushedAt(reasons []string) bool {
	for _, r := range reasons {
		if strings.Contains(r, "all-in for the kill") {
			return true
		}
	}
	return false
}

// TestPushCountsAureliasGainAtHerController is seed 31510008 turn 24's
// shape: seat 1 on 6 with Aurelia and a 2/2 untapped. The bot has a 4/4
// flier and four 2/2s. All five through the best blocks deal 6, but the
// fifth attacker sets off Aurelia and seat 1 goes to 9; four attackers
// deal 4. No kill is on, so the bot does not swing all-in at seat 1.
func TestPushCountsAureliasGainAtHerController(t *testing.T) {
	board := []protocol.CardView{
		aurelia(cardID(30), 1),
		creature(cardID(31), 1, "Grizzly Bears", 2, 2),
		creature(cardID(10), 0, "Angel", 4, 4, keywords("flying")),
	}
	mine := []string{cardID(10)}
	for i := 0; i < 4; i++ {
		board = append(board, creature(cardID(11+i), 0, "Human", 2, 2))
		mine = append(mine, cardID(11+i))
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(25)), newSeat(1, withLife(6)), newSeat(2, withLife(30))}
	sent, why := declareUntilPass(t, heuristic.New(), seats, board, mine, []int{1, 2})
	if pushedAt(why) {
		t.Errorf("sent %v all-in (%q); Aurelia's 3 life leaves seat 1 on 9 against 6 through", sent, why)
	}
	off, offWhy := declareUntilPass(t, noPushReadsPunisherGain(), seats, board, mine, []int{1, 2})
	if !pushedAt(offWhy) {
		t.Errorf("back-out: with the switch off the bot should still push at seat 1, as before (sent %v, %q)", off, offWhy)
	}
}

// TestPushStillKillsPastAureliasGain: the same board with seat 1 on 3.
// Five attackers deal 6 against 3 + 3, so the push is still lethal.
func TestPushStillKillsPastAureliasGain(t *testing.T) {
	board := []protocol.CardView{
		aurelia(cardID(30), 1),
		creature(cardID(31), 1, "Grizzly Bears", 2, 2),
		creature(cardID(10), 0, "Angel", 4, 4, keywords("flying")),
	}
	mine := []string{cardID(10)}
	for i := 0; i < 4; i++ {
		board = append(board, creature(cardID(11+i), 0, "Human", 2, 2))
		mine = append(mine, cardID(11+i))
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(25)), newSeat(1, withLife(3)), newSeat(2, withLife(30))}
	sent, why := declareUntilPass(t, heuristic.New(), seats, board, mine, []int{1, 2})
	if !pushedAt(why) || len(sent[1]) < 3 {
		t.Errorf("sent %v (%q); want the kill at seat 1 on 3", sent, why)
	}
}

// TestPushAtAureliasOpponentIgnoresHerGain: Aurelia is seat 2's, so her
// 3 life goes to seat 2, not to the seat on 6 the bot can kill.
func TestPushAtAureliasOpponentIgnoresHerGain(t *testing.T) {
	board := []protocol.CardView{
		tappedCard(aurelia(cardID(30), 2)),
		creature(cardID(31), 1, "Grizzly Bears", 2, 2),
		creature(cardID(32), 1, "Grizzly Bears", 2, 2),
		creature(cardID(10), 0, "Angel", 4, 4, keywords("flying")),
	}
	mine := []string{cardID(10)}
	for i := 0; i < 4; i++ {
		board = append(board, creature(cardID(11+i), 0, "Human", 2, 2))
		mine = append(mine, cardID(11+i))
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(25)), newSeat(1, withLife(6)), newSeat(2, withLife(30))}
	if _, why := declareUntilPass(t, heuristic.New(), seats, board, mine, []int{1, 2}); !pushedAt(why) {
		t.Errorf("no push at seat 1 (%q); Aurelia's gain is seat 2's", why)
	}
}
