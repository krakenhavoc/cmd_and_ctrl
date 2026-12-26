package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_kills_trample_test.go pins Config.CrackKillsGangTramplers
// (#8419): seed 1572002, round 12, cut down. I am on 5 with a 15/15
// flier, two 5/6s, a 4/4 and three 1/1s, all untapped; the last
// opponent is on 31 with a 12/12 trampler and a summoning-sick 4/3.
// The two 5/6s double-block the trampler and nothing gets through, so
// the crack-back can't kill me and there is no "dead anyway" swing.
func gangTramplerBoard() protocol.GameView {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Gluttonous Hellkite", 15, 15, keywords("flying")),
		creature(cardID(2), 0, "Tarmogoyf A", 5, 6),
		creature(cardID(3), 0, "Tarmogoyf B", 5, 6),
		creature(cardID(4), 0, "Elemental", 4, 4),
		creature(cardID(5), 0, "Insect A", 1, 1),
		creature(cardID(6), 0, "Insect B", 1, 1),
		creature(cardID(7), 0, "Insect C", 1, 1),
		creature(cardID(900), 1, "Ancient Stone Idol", 12, 12, keywords("trample")),
		creature(cardID(901), 1, "Geode Rager", 4, 3, sick()),
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(5)), newSeat(1, withLife(31)), newSeat(2, withEliminated()), newSeat(3, withEliminated())}
	return newView(seats, withBattlefield(cards...), withTurn(40, 0, "declare_attackers"))
}

// gangTramplerInput is the window after the Hellkite's attack is
// declared, as in the game: the rest are still home.
func gangTramplerInput(t *testing.T) aiseat.Input {
	v := gangTramplerBoard()
	v.Battlefield.Cards[0].Tapped = true
	v.Battlefield.Cards[0].AttackingTarget = v.Seats[1].ID
	moves := []legal.Move{passMove(0)}
	for i := 2; i <= 7; i++ {
		moves = append(moves, attackMove(t, 0, cardID(i), 1))
	}
	return input(0, v, moves...)
}

func TestCrackKillsReadGangBlockedTramplers(t *testing.T) {
	in := gangTramplerInput(t)
	if d := decideWith(t, in, nil); strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s): two 5/6s hold the 12/12 trampler, the crack-back can't kill me", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.CrackKillsGangTramplers = false })
	if !strings.Contains(off.Reason, "only out") {
		t.Fatalf("knob off: decided %q (%s); the one-blocker read calls the 12/12 lethal", chose(t, in, off), off.Reason)
	}
}

// With one 5/6 and a 4/4 home, and the last opponent on 8, the 12/12
// gets 2 or more through whatever blocks it and the 4/3 is free if both
// block it: still dead anyway, and 9 power reaches 8.
func TestCrackKillsStillSeesAnUnheldTrampler(t *testing.T) {
	v := gangTramplerBoard()
	var cards []protocol.CardView
	for _, c := range v.Battlefield.Cards {
		if c.Name == "Tarmogoyf A" || c.Name == "Elemental" || c.Controller != v.Seats[0].ID {
			cards = append(cards, c)
		}
	}
	v.Battlefield.Cards = cards
	v.Seats[1].Life = 8
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(2), 1), attackMove(t, 0, cardID(4), 1))
	if d := decideWith(t, in, nil); !strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s): the 12/12 and the 4/3 kill me whatever blocks: dead anyway", chose(t, in, d), d.Reason)
	}
}
