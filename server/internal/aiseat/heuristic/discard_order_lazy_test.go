package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// discard_order_lazy_test.go is #10176: the runner asks for
// DiscardPrice before every move it makes (aiseat's enumerationOrder),
// and only a discard reads the answer. The kept-hand elimination
// (cleanup_kept_hand.go, #8314) is built on the first price asked for.
// On develop 6a22a272c it ran when DiscardPrice was called: seed
// 99106003 spent 54% of a four-minute game there.

// TestDiscardPriceDefersTheKeptHandOrder asks for the order at
// upheavalWindow's hand of 24 with seven the maximum, so seventeen are
// owed and the elimination is 17 rounds over the hand. Asking for the
// order must cost what it costs with the elimination switched off.
func TestDiscardPriceDefersTheKeptHandOrder(t *testing.T) {
	v, _ := upheavalWindow()
	in := input(0, v)
	on, off := heuristic.New(), keptHandOff()
	built := testing.AllocsPerRun(5, func() { _ = on.DiscardPrice(in) })
	flat := testing.AllocsPerRun(5, func() { _ = off.DiscardPrice(in) })
	if built > flat+16 {
		t.Fatalf("DiscardPrice allocated %.0f times with the kept-hand order on and %.0f with it off: the order is built before a price is asked for", built, flat)
	}
}

// TestDeferredKeptHandOrderAnswersTheSamePrices prices every card of the
// window twice: in hand order from one DiscardPrice, and in reverse from
// another, so the first price each asks for differs. Every answer is the
// same, and the kept-hand order still keeps #8314's lands.
func TestDeferredKeptHandOrderAnswersTheSamePrices(t *testing.T) {
	v, hand := upheavalWindow()
	p := heuristic.New()
	fwd, rev := p.DiscardPrice(input(0, v)), p.DiscardPrice(input(0, v))
	if fwd == nil || rev == nil {
		t.Fatal("DiscardPrice is nil")
	}
	got := make([]float64, len(hand))
	for i := range hand {
		got[i] = fwd(legal.TargetCandidate{ID: uuid.MustParse(hand[i].InstanceID)})
	}
	for i := len(hand) - 1; i >= 0; i-- {
		if r := rev(legal.TargetCandidate{ID: uuid.MustParse(hand[i].InstanceID)}); r != got[i] {
			t.Errorf("card %d (%s %s): %v in hand order, %v in reverse", i, hand[i].Name, hand[i].ManaCost, got[i], r)
		}
	}
	if lands := landsDiscarded(t, p, v, hand, len(hand)-7); lands > 6 {
		t.Errorf("the deferred order discards %d of 8 lands: #8314's kept-hand order is not applied", lands)
	}
}
