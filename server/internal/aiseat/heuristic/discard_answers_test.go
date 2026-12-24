package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func wantDiscard(t *testing.T, in aiseat.Input, p *heuristic.Policy, want string) {
	t.Helper()
	if got := chose(t, in, decide(t, p, in)); got != "discard "+want {
		t.Errorf("chose %q, want %q", got, "discard "+want)
	}
}

// Config.DiscardKeepsAnswers (discard_answers.go, #7242), from
// judged-d085e272-341-s2: a 1/1 that destroys a permanent is kept over a
// 1/2 that doesn't, but not over a real threat.
func TestDiscardKeepsTheAnswer(t *testing.T) {
	healer := creature(cardID(1), 0, "Healer", 1, 2, withCost("{2}{W}"))
	priest := creature(cardID(2), 0, "Priest", 1, 1, withCost("{W}{B}"))
	priest.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	threat := creature(cardID(3), 0, "Threat", 4, 4, withCost("{3}{G}"))

	off := heuristic.DefaultConfig()
	off.DiscardKeepsAnswers = false
	in := ownDiscard(t, 30, 6, healer, priest)
	wantDiscard(t, in, heuristic.NewWithConfig(off), "Priest")
	wantDiscard(t, in, heuristic.New(), "Healer")
	wantDiscard(t, ownDiscard(t, 30, 6, threat, priest), heuristic.New(), "Priest")
}

// An answer the bot can never use (discard_dead_cards.go) is no answer: at
// 2 life under Kaervek the counterspell is worth no more for being one.
func TestDiscardKeepsNoDeadAnswer(t *testing.T) {
	price := func(answers bool) float64 {
		in := kaervekDiscard(t, 2, 1)
		if answers {
			ps := &protocol.PurposeView{Answers: &[]string{"remove"}}
			in.View.Seats[0].Hand.Cards[0].Purpose = ps
		}
		return rankValue(t, heuristic.New(), in, "discard Mana Leak")
	}
	if with, without := price(true), price(false); !nearly(with, without) {
		t.Errorf("a dead counterspell's discard priced %.2f declared an answer, %.2f undeclared; want the same", with, without)
	}
}
