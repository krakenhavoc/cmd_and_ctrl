package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_refund_test.go is the rest of #6657: Mana Drain's refund is
// priced, and a wipe that takes the bot's commander is charged its tax.

// Holding Counterspell and Mana Drain against a Wurmcoil Engine, the bot
// answers with Mana Drain, which is the same counter and six mana next
// turn (judged-c5f40132-1204-s3, -1482-s3).
func TestManaDrainIsTheCounterThatPaysBack(t *testing.T) {
	wurm := creature(cardID(30), 1, "Wurmcoil Engine", 6, 6, keywords("lifelink", "deathtouch"))
	wurm.ManaCost = "{6}"
	in := threatTable(t, wurm, nil)
	drain := spell(cardID(2), 0, "Mana Drain", "{U}{U}")
	drain.Purpose = &protocol.PurposeView{CounterRefundsMana: true}
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, drain)
	in.View.Seats[0].Hand.Count++
	in.Moves = append(in.Moves, castMove(t, 0, drain.InstanceID, "Drain it", cardTarget(wurm.InstanceID)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Drain it" {
		t.Errorf("the heuristic chose %q, want Mana Drain", got)
	}
	if got := chose(t, in, decide(t, noCounterThreat(), in)); got == "Drain it" {
		t.Errorf("with PriceCounterThreat off the heuristic still chose Mana Drain; the test no longer shows the difference")
	}
}

// A wipe that takes the bot's commander and a creature of its own, while
// each opponent loses a creature of the same size, is countered: the
// commander comes back two mana dearer (judged-b1ff2c1d-1510-s3).
func TestCounterAWipeThatTakesTheCommander(t *testing.T) {
	cmdr := creature(cardID(10), 0, "Y'shtola", 2, 4)
	cmdr.IsCommander = true
	board := []protocol.CardView{
		cmdr,
		creature(cardID(11), 0, "Strix", 1, 1, keywords("flying", "deathtouch")),
		creature(cardID(12), 1, "Archer", 3, 1),
		creature(cardID(13), 2, "Raider", 4, 2),
		creature(cardID(14), 3, "Token", 1, 1),
	}
	in := threatTable(t, opponentWrath(), nil, board...)
	got := chose(t, in, decide(t, heuristic.New(), in))
	t.Logf("chose %q", got)
	if got != "Counter it" {
		t.Errorf("the heuristic chose %q, want to counter the wipe that takes its commander", got)
	}
}
