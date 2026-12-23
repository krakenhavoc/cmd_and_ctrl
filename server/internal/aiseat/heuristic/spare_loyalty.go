package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// spare_loyalty.go is Weights.SpareLoyalty (#6665): loyalty a planeswalker
// has no ability to spend on is worth less per counter.
//
// Every counter was worth Weights.Loyalty however many there were. The
// Aetherspark on 31, whose dearest ability costs ten, paid the full price
// of five counters for its −5 and drew two cards for 0.40, against 1.30
// for the +1 that made it 32 (judged-cb835e6b-1380-s3).
//
// The counters priced in full are the ones the planeswalker can use: its
// dearest fixed minus ability and one more, the counter that keeps it on
// the battlefield afterwards (CR 704.5i), and never fewer than the loyalty
// it enters with (CR 306.5b), so a cast is priced as before and a walker
// with only small minus abilities keeps the activations it was printed
// with. A counter past those still soaks up a point of damage, so it is
// worth less, not nothing. A −X ability can spend any number and a
// planeswalker with no minus ability gives no measure of enough: both keep
// the full price throughout.
//
// A planeswalker that cannot be attacked is not treated apart. Its spare
// counters stop only burn, but the difference is small, and most such
// effects end.
//
// loyaltyWorth is the one price of loyalty. The board evaluation, a
// loyalty ability's cost, counters removed as another cost and a
// proliferate all read it, so the move that spends a counter is charged
// exactly what the evaluation said the counter was worth.

// usableLoyalty is how many of c's loyalty counters are priced in full. ok
// is false when all of them are.
func usableLoyalty(c *protocol.CardView) (n int, ok bool) {
	if c == nil {
		return 0, false
	}
	dearest := 0
	for i := range c.ActivatedAbilities {
		a := &c.ActivatedAbilities[i]
		if a.LoyaltyCostX {
			return 0, false
		}
		if a.LoyaltyCost != nil {
			dearest = max(dearest, -*a.LoyaltyCost)
		}
	}
	if dearest == 0 {
		return 0, false
	}
	return max(dearest+1, c.StartingLoyalty), true
}

// splitLoyalty is n loyalty counters on c as those priced in full and the
// spare ones.
func (w Weights) splitLoyalty(c *protocol.CardView, n int) (full, spare int) {
	if w.SpareLoyalty != 0 {
		if usable, ok := usableLoyalty(c); ok && n > usable {
			return usable, n - usable
		}
	}
	return n, 0
}

// loyaltyWorth is what n loyalty counters on c are worth.
func (w Weights) loyaltyWorth(c *protocol.CardView, n int) float64 {
	full, spare := w.splitLoyalty(c, n)
	return w.Loyalty*float64(full) + w.SpareLoyalty*float64(spare)
}

// loyaltyChange is what c's worth changes by when its loyalty moves by
// delta. The counters are subtracted, not the prices, so a change with no
// spare counter in it is exactly Loyalty a counter: rounding in a
// difference of two prices would break ties between equal moves. A nil c is
// priced at the full rate.
func (w Weights) loyaltyChange(c *protocol.CardView, delta int) float64 {
	have := 0
	if c != nil {
		have = c.Counters["loyalty"]
	}
	full, spare := w.splitLoyalty(c, have)
	fullAfter, spareAfter := w.splitLoyalty(c, have+delta)
	return w.Loyalty*float64(fullAfter-full) + w.SpareLoyalty*float64(spareAfter-spare)
}
