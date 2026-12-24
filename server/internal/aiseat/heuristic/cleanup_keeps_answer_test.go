package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cleanup_keeps_answer_test.go is #7608's Config.CleanupKeepsAnswer: one
// card over hand size, a spare card is discarded before held removal.

// pathlike is one-mana removal, the cheapest card to keep but one.
func pathlike(id string) protocol.CardView {
	c := myMortify(id)
	c.Name, c.ManaCost = "Mortify", "{W}"
	return c
}

// cleanupAlone is today's heuristic without DiscardKeepsAnswers (#7242),
// which alone keeps the removal over a spare card of its own price.
func cleanupAlone() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.DiscardKeepsAnswers = false
	return c
}

func TestASpareCardIsDiscardedBeforeHeldRemoval(t *testing.T) {
	// A one-mana cantrip keeps the same 1.00 as the removal and stands
	// behind it in hand, so the discard takes the removal first.
	spare := spell(cardID(60), 0, "Whim", "{W}")
	extra := append(sevenBig()[:6], spare)
	in, label := cleanupTable(t, "end", extra)
	in.View.Seats[0].Hand.Cards[0] = pathlike(cardID(20))

	off := cleanupAlone()
	off.CleanupKeepsAnswer = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != label {
		t.Fatalf("with the switch off the heuristic chose %q, want %q: the test shows nothing", got, label)
	}
	p := heuristic.NewWithConfig(cleanupAlone())
	d := decide(t, p, in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Fatalf("chose %q (%q), want the removal held", got, d.Reason)
	}
	// The cleanup's discard then takes the spare card, not the removal.
	in.View.Turn.Step = "cleanup"
	order := p.DiscardPrice(in)
	price := func(id string) float64 { return order(legal.TargetCandidate{ID: uuid.MustParse(id)}) }
	if rem, sp := price(cardID(20)), price(cardID(60)); rem <= sp {
		t.Errorf("the discard keeps the removal at %.2f and the spare card at %.2f", rem, sp)
	}
	// The next turn's discard prices it as ever.
	in.View.Turn.Seq++
	order = p.DiscardPrice(in)
	if rem, sp := price(cardID(20)), price(cardID(60)); rem != sp {
		t.Errorf("a turn later the removal keeps %.2f and the spare card %.2f, want them equal", rem, sp)
	}
}

// With every other card worth keeping, or two cards to discard, the
// removal is cast as #6969 has it, unless DiscardKeepsAnswers prices it over
// both cards the discard then takes: holding it loses nothing.
func TestRemovalIsStillReleasedBeforeADearDiscard(t *testing.T) {
	for name, extra := range map[string][]protocol.CardView{
		"no spare card": sevenBig(),
		"two cards over": append(sevenBig()[:6],
			spell(cardID(60), 0, "Whim", "{W}"), spell(cardID(61), 0, "Whim", "{W}")),
	} {
		in, label := cleanupTable(t, "end", extra)
		in.View.Seats[0].Hand.Cards[0] = pathlike(cardID(20))
		if d := decide(t, heuristic.NewWithConfig(cleanupAlone()), in); chose(t, in, d) != label {
			t.Errorf("%s: chose %q (%q), want %q", name, chose(t, in, d), d.Reason, label)
		}
		want := label
		if name == "two cards over" {
			want = "Pass priority"
		}
		if d := decide(t, heuristic.New(), in); chose(t, in, d) != want {
			t.Errorf("%s, with DiscardKeepsAnswers: chose %q (%q), want %q", name, chose(t, in, d), d.Reason, want)
		}
	}
}
