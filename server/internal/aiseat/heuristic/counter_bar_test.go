package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_bar_test.go is #6657's Config.CounterBarAtMe: a counter at an
// opponent's spell aimed at the bot clears PassThreshold, because that
// spell has no later window and keepsCounter already prices the wait.

func instantCounterBar() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterBarAtMe = false
	return heuristic.NewWithConfig(c)
}

// emptyHandedThreat is threatTable with the opponents' hands empty, so
// keepsCounter's reserve is one draw each and a small threat is not kept.
func emptyHandedThreat(t *testing.T, cast protocol.CardView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	in := threatTable(t, cast, nil, board...)
	for i := range in.View.Seats {
		if i > 0 {
			in.View.Seats[i].Hand.Count = 0
		}
	}
	return in
}

// A Wrath at the bot's lone 1/1 at an empty-handed table: worth a
// counter (about 1.45), under the 1.50 instant bar. The bar now lets it
// through; the old bar passed.
func TestACounterAtAWipeAimedAtTheBotTakesThePassBar(t *testing.T) {
	in := emptyHandedThreat(t, opponentWrath(), creature(cardID(10), 0, "Elf", 1, 1))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Errorf("the heuristic chose %q, want to counter the Wrath at its board", got)
	}
	if got := chose(t, in, decide(t, instantCounterBar(), in)); got != "Pass priority" {
		t.Errorf("with CounterBarAtMe off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A spell that is not aimed at the bot keeps the instant bar: a
// Divination is a draw for its caster, worth less than the counter.
func TestACounterAtADrawKeepsTheInstantBar(t *testing.T) {
	c := spell(cardID(30), 1, "Divination", "{2}{U}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Draws: 2}
	in := emptyHandedThreat(t, c)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q at a Divination, want to keep the counter", got)
	}
}
