package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// binned_self_return.go is #7331's Config.BinnedCardReturnsItself: a card
// that returns itself from the graveyard, for mana and life the bot will
// have, keeps part of its worth when a surveil puts it there.
//
// A Surveil 2 kept Reassembling Skeleton on top beside Counterpoint, though
// "{1}{B}: Return this card from your graveyard to the battlefield tapped"
// makes it nearly as good in the graveyard, and binning it draws a fresh
// card (judged-79629853-941-s0).
//
// It is the discard's rule (discard_return.go) asked of the next draw: the
// card keeps FuelRecast of its price, and that share already stands for the
// cost and the window its return needs. The row declares the return and its
// whole price (Purpose.SelfReturn), so a return that also wants a sacrifice,
// a discard or a board condition declares nothing and earns nothing.
//
// It is a switch of its own beside BinnedCardsReturn because the rule is
// another one: there a permanent of the bot's returns the best creature for
// nothing, and the card is worth its whole body; here the card pays its own
// way back, so whether the bot can pay decides it.
//
// Nothing is credited for
//
//   - a land, which the bot wants as its land drop, not later;
//   - a price the bot can't pay with its sources and the lands in its hand,
//     by amount or by colour, after the self-returns already in its
//     graveyard have had their mana: a second Skeleton is no use to a bot
//     that can only pay for one;
//   - any card while a permanent exiles what would go to the bot's
//     graveyard (Rest in Peace, an opponent's Leyline of the Void).

// binnedCardsValue is what the cards a surveil bins are worth in the bot's
// graveyard: one of them to its best free return (binnedReturnValue), and
// the rest to their own returns. A card comes back once, so it is never
// credited with both.
func (p *Policy) binnedCardsValue(st *state, source string, binned []*protocol.CardView) float64 {
	plain := make([]*protocol.CardView, len(binned))
	for i, c := range binned {
		plain[i] = withoutRows(c)
	}
	best := p.binnedReturnValue(st, source, plain)
	if !p.cfg.BinnedCardReturnsItself {
		return best
	}
	best = max(best, p.selfReturnsValue(st, binned, nil))
	for i, c := range binned {
		if free := p.binnedReturnValue(st, source, plain[i:i+1]); free > 0 {
			best = max(best, free+p.selfReturnsValue(st, binned, c))
		}
	}
	return best
}

// selfReturnsValue credits each of the binned cards but `except` that
// returns itself for a price the bot can still pay.
func (p *Policy) selfReturnsValue(st *state, binned []*protocol.CardView, except *protocol.CardView) float64 {
	if st.seat == nil {
		return 0
	}
	mana := st.manaSources()
	for i := range st.seat.Graveyard.Cards {
		if r := selfReturn(&st.seat.Graveyard.Cards[i]); r != nil {
			mana -= manaValue(r.Mana, 0)
		}
	}
	share := min(max(p.cfg.FuelRecast, 0), 1)
	var v float64
	for _, c := range binned {
		if c == nil || c == except || isLand(c) || st.deathStopped(c) {
			continue
		}
		r := selfReturn(c)
		if r == nil || (r.Life > 0 && r.Life >= st.myLife()) {
			continue
		}
		// An empty price is free, whatever the mana is committed to.
		if r.Mana != "" {
			if st.manaShort(p.cfg, &protocol.CardView{InstanceID: c.InstanceID, ManaCost: r.Mana}, mana, "") > 0 {
				continue
			}
			mana -= manaValue(r.Mana, 0)
		}
		v += share * max(st.drawValue(p.cfg, withoutRows(c)), 0)
	}
	return v
}

// selfReturn is the return card c declares for itself, or nil.
func selfReturn(c *protocol.CardView) *protocol.SelfReturnView {
	for i := range c.AbilityRows {
		if ps := c.AbilityRows[i].Purpose; ps != nil && ps.SelfReturn != nil {
			return ps.SelfReturn
		}
	}
	return nil
}

// withoutRows is c as a surveil's option read before it carried ability
// rows, so the prices that count rows are the ones they were.
func withoutRows(c *protocol.CardView) *protocol.CardView {
	if c == nil || c.AbilityRows == nil {
		return c
	}
	out := *c
	out.AbilityRows = nil
	return &out
}
