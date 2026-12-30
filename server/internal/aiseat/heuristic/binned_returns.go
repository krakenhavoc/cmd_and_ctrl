package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// binned_returns.go is #7331's Config.BinnedCardsReturn: a creature card
// that a surveil or explore puts into the bot's graveyard is worth its body
// on the battlefield when a return the bot already has will bring it back
// for no card and no mana.
//
// surveilValue priced the graveyard as the bottom of the library, so the
// bot kept H.E.R.B.I.E. on top with Mirko, Obsessive Theorist out, whose
// end step returns a creature for nothing (judged-ee4d0c2f-2194-s3), and
// kept Ancient Stone Idol on top of Charnel Serenade's own surveil, whose
// next clause then found an empty graveyard (judged-a55be65c-2266-s3).
//
// Two returns count, both declared on the wire:
//
//   - a triggered row on the bot's battlefield that fires at each of its
//     end steps (`fires: your_end_step`) and puts a creature card of its
//     graveyard onto the battlefield, within the row's own limit: less
//     power than its source (Mirko), or a mana value within the bot's
//     experience counters (Meren of Clan Nel Toth);
//   - the spell whose surveil is being answered, when it then returns a
//     creature card (`surveils_then_returns_creature`).
//
// Each brings back one creature, so the cards binned are worth together
// only what the best of them adds over the best creature already in the
// graveyard, as a search into the graveyard is priced (library_pick.go). A
// reanimation spell in hand is not counted: it costs its card and its mana.

// binnedReturnValue is what the cards about to be put into the bot's
// graveyard are worth to its best free return. source is the card whose
// effect bins them, "" when that can't matter.
func (p *Policy) binnedReturnValue(st *state, source string, binned []*protocol.CardView) float64 {
	if !p.cfg.BinnedCardsReturn || st.seat == nil || len(binned) == 0 {
		return 0
	}
	var v float64
	gain := func(returns func(*protocol.CardView) bool) {
		best, had := 0.0, 0.0
		for _, c := range binned {
			if c != nil && isCreature(c) && returns(c) {
				best = max(best, p.returnedPermanentValue(st, c))
			}
		}
		if best <= v {
			return
		}
		for i := range st.seat.Graveyard.Cards {
			if c := &st.seat.Graveyard.Cards[i]; isCreature(c) && returns(c) {
				had = max(had, p.returnedPermanentValue(st, c))
			}
		}
		v = max(v, best-had)
	}
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			if e := freeReturn(&b.AbilityRows[i]); e != nil {
				gain(func(c *protocol.CardView) bool { return st.returnReaches(b, e, c) })
			}
		}
	}
	if s := st.stack[source]; s != nil && !s.Unimplemented && s.Purpose != nil && s.Purpose.SurveilsThenReturnsCreature {
		gain(func(*protocol.CardView) bool { return true })
	}
	return v
}

// freeReturn is the target entry of a row that returns a creature card to
// the battlefield at each of its controller's end steps, or nil.
func freeReturn(r *protocol.AbilityRowView) *protocol.TargetPurposeView {
	if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "your_end_step" || r.Purpose.Targets == nil {
		return nil
	}
	for i := range *r.Purpose.Targets {
		if e := &(*r.Purpose.Targets)[i]; e.Reanimates && e.ReturnTerms == nil || e.ReturnsWithinExperience {
			return e
		}
	}
	return nil
}

// returnReaches reports whether src's return e puts creature card c onto
// the battlefield, as its limit is met now.
func (st *state) returnReaches(src *protocol.CardView, e *protocol.TargetPurposeView, c *protocol.CardView) bool {
	switch {
	case e.ReturnsWithinExperience:
		return manaValue(c.ManaCost, 0) <= st.seat.Counters["experience"]
	case e.LesserPower:
		return c.Power < src.Power
	}
	return true
}
