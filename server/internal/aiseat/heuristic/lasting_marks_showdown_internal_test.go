package heuristic

import (
	"strings"
	"testing"
)

// #8434: data107 seed 10710504, turn 2, heads-up. Spectacular Showdown's
// only legal pick was the opponent's Copy Catchers. With no declared
// purpose the pick was priced as removal (+4.91) and beat casting Kaust
// (+4.81): the Faerie got double strike for good and, goaded, hit the bot.
// The card now declares its pick a lasting benefit, so #7635's
// PriceLastingMarks prices it as a gift.
const showdownAtCopyCatchers = "testdata/data107-showdown-at-copy-catchers.json.gz"

func TestShowdownAtAnOpponentsCreatureIsAGift(t *testing.T) {
	in := loadTestdataInput(t, showdownAtCopyCatchers)
	if got := decideLabel(t, DefaultConfig(), in); strings.HasPrefix(got, "Cast Spectacular Showdown") || !strings.HasPrefix(got, "Cast Kaust") {
		t.Errorf("heads-up, the Showdown's only pick is the opponent's Copy Catchers: chose %q, want Kaust", got)
	}
	off := DefaultConfig()
	off.PriceLastingMarks = false
	if got := decideLabel(t, off, in); !strings.HasPrefix(got, "Cast Spectacular Showdown targeting Copy Catchers") {
		t.Errorf("PriceLastingMarks off: chose %q, want the Showdown at Copy Catchers as logged", got)
	}
}

// #8434: data107 seed 10710400, turn 5, heads-up. Will of the Sultai's
// counters mode put X +1/+1 counters (X its lands) on the opponent's
// Raging Regisaur, priced as removal (+10.13). Its mode now declares the
// pick a lasting benefit: the bot casts a creature instead, and the mode's
// best pick at an opponent's creature is worth less than at its own.
const sultaiAtRegisaur = "testdata/data107-sultai-counters-at-regisaur.json.gz"

func TestSultaiCountersAtAnOpponentsCreatureAreAGift(t *testing.T) {
	in := loadTestdataInput(t, sultaiAtRegisaur)
	if got := decideLabel(t, DefaultConfig(), in); strings.Contains(got, "Raging Regisaur") || strings.Contains(got, "Runic Armasaur") {
		t.Errorf("chose %q: counters on the opponent's creature", got)
	}
	off := DefaultConfig()
	off.PriceLastingMarks = false
	if got := decideLabel(t, off, in); !strings.HasPrefix(got, "Cast Will of the Sultai") || !(strings.Contains(got, "Raging Regisaur") || strings.Contains(got, "Runic Armasaur")) {
		t.Errorf("PriceLastingMarks off: chose %q, want the counters at an opponent's creature as logged", got)
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	bestOwn, bestOpp := -1e9, -1e9
	for _, m := range in.Moves {
		if !strings.HasPrefix(m.Label, "Cast Will of the Sultai (Put X") {
			continue
		}
		v, _ := p.valueOf(st, m)
		if strings.Contains(m.Label, "Raging Regisaur") || strings.Contains(m.Label, "Runic Armasaur") || strings.Contains(m.Label, "Pantlaza") {
			bestOpp = max(bestOpp, v)
		} else {
			bestOwn = max(bestOwn, v)
		}
	}
	if bestOpp >= bestOwn {
		t.Errorf("counters mode: best pick at an opponent's creature %.2f, at the bot's own %.2f", bestOpp, bestOwn)
	}
}
