package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cleanup_kept_hand.go is Config.CleanupPricesKeptHand (#8314): the
// cleanup discard prices the cards it throws away against the hand it
// keeps.
//
// discardKeepPrice reads the whole hand: a land sees every other land in
// hand as a future drop (surplus_land.go's landsCoverCap), and a spell
// counts them all toward castable (card_choices.go's manaShort). After
// Upheaval, at four sources with eight lands among 24 cards, every land
// saw the other seven reach RampWantCap, so none kept DiscardLandFloor,
// and Griselbrand kept 13.05 as if it were castable. The discard of
// seventeen threw away all eight lands (data97, seed 9797601 turn 10),
// and after Griselbrand's draw of 21 another seat did the same
// (9797400 turn 4).
//
// With the switch on, a subset is priced card by card as before, but
// each card it discards is priced as if it alone were added back to the
// cards the subset keeps: a land whose kept lands fall short of the cap
// keeps its floor, and a spell the kept lands can't cast is far from
// castable. The order fed to the enumerator (discard_order.go) is built
// the same way, by greedy elimination: the card priced lowest goes,
// the rest are priced again without it, and so on for the cards owed.

// withHandOut runs f with the cards named in out taken out of the bot's
// own hand, as seatHand and st.seat see it. The view itself is not
// changed: st.seat is a copy for the call.
func (st *state) withHandOut(out map[string]bool, f func()) {
	if st.seat == nil || len(out) == 0 {
		f()
		return
	}
	orig := st.seat
	cp := *orig
	kept := make([]protocol.CardView, 0, len(orig.Hand.Cards))
	for i := range orig.Hand.Cards {
		if !out[orig.Hand.Cards[i].InstanceID] {
			kept = append(kept, orig.Hand.Cards[i])
		}
	}
	cp.Hand.Cards = kept
	st.seat = &cp
	defer func() { st.seat = orig }()
	f()
}

// keptHandCost is what discarding ids costs the bot with the switch on:
// the sum of each card's discardKeepPrice against the hand the discard
// keeps plus that card. Off, it is the sum against the whole hand.
func (st *state) keptHandCost(cfg Config, ids []string) float64 {
	var v float64
	if !cfg.CleanupPricesKeptHand {
		for _, id := range ids {
			v += st.discardKeepPrice(cfg, id)
		}
		return v
	}
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	for _, id := range ids {
		out[id] = false
		st.withHandOut(out, func() { v += st.discardKeepPrice(cfg, id) })
		out[id] = true
	}
	return v
}

// keptHandOrder is the cleanup order with the switch on: the price of
// each card in the bot's hand, lower discarded first. The cards owed
// (hand size less the maximum) are chosen by greedy elimination and
// priced below every other card in the order they went; the rest keep
// their cleanupPrice against the hand without those. Nil when at most
// one card is owed (its first pick is the flat price, and so are the
// single cards offered after it) or the switch is off, for
// discard_order.go's flat price.
func (p *Policy) keptHandOrder(st *state) map[string]float64 {
	if !p.cfg.CleanupPricesKeptHand || st.seat == nil {
		return nil
	}
	hand := st.seat.Hand.Cards
	owed := len(hand) - st.seat.MaxHandSize
	if st.seat.MaxHandSize <= 0 || owed <= 1 || owed >= len(hand) {
		return nil
	}
	out := make(map[string]bool, owed)
	order := make(map[string]float64, len(hand))
	// The rank floor sits below any keep price.
	const floor = -1e6
	for step := 0; step < owed; step++ {
		pick, low := "", 0.0
		st.withHandOut(out, func() {
			for i := range hand {
				id := hand[i].InstanceID
				if out[id] {
					continue
				}
				// Ties go to the card earlier in hand (#7387).
				if v := p.cleanupPrice(st, id); pick == "" || v < low {
					pick, low = id, v
				}
			}
		})
		out[pick] = true
		order[pick] = floor + float64(step)
	}
	st.withHandOut(out, func() {
		for i := range hand {
			if id := hand[i].InstanceID; !out[id] {
				order[id] = p.cleanupPrice(st, id)
			}
		}
	})
	return order
}
