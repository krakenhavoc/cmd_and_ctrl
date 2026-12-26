package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_counted_draw.go is Config.PlanCountedDrawsLast (#6655): a draw
// counted over the bot's creatures goes after the creatures that add to
// the count.
//
// §4's order casts the rest by value, highest first. Armorcraft Judge
// ("draw a card for each creature you control with a +1/+1 counter")
// is worth more than a one-mana dork, so a plan of the Judge, Birds of
// Paradise and Elvish Mystic under Grumgully, the Generous cast the
// Judge first and drew one card, where the dorks first, each entering
// with Grumgully's counter, draw three (judged-f542c2b6-444-s3). A
// player casts what the draw counts first. So a member whose declared
// draw counts the bot's creatures ("creatures"), or those with a +1/+1
// counter ("creatures_with_plus_one_counter", only creatures that will
// enter with one), and that makes no mana, goes after every member
// that adds to that count.

// planCountedDrawClass is the place in §4's order of a counted draw with
// a member that adds to its count: after the rest.
const planCountedDrawClass = 3

// orderCountedDrawsLast moves each candidate whose counted draw another
// candidate adds to after the rest of the window's candidates.
func (p *Policy) orderCountedDrawsLast(st *state, cands []*planCandidate) {
	if !p.cfg.PlanCountedDrawsLast {
		return
	}
	for _, c := range cands {
		if len(c.adds) > 0 {
			continue
		}
		if p.orderSubtypeDrainLast(st, c, cands) { // #8385
			continue
		}
		ps := castPurpose(c.card, decode[castParams](c.move.Params))
		if ps.drawsCounted == drawsSubtypeYouControl && !p.cfg.PriceSubtypeCountedDraws {
			continue
		}
		for _, f := range cands {
			if f != c && st.addsToCountedDraw(ps, f.card) {
				c.class, c.baseClass = planCountedDrawClass, planCountedDrawClass
				break
			}
		}
	}
}

// addsToCountedDraw reports whether casting creature c adds one to a
// draw that counts `kind` on the bot's board.
func (st *state) addsToCountedDraw(ps purposeSet, c *protocol.CardView) bool {
	if ps.drawsCounted == drawsSubtypeYouControl {
		// #8385 (subtype_draws.go): any permanent of the subtype counts.
		return st.subtypeDrawCounts(c, ps.drawCountSubtype)
	}
	if c == nil || !isCreature(c) {
		return false
	}
	switch ps.drawsCounted {
	case "creatures":
		return true
	case "creatures_with_plus_one_counter":
		return st.entersWithPlusOneCounter(c)
	}
	return false
}

// entersWithPlusOneCounter reports whether creature c, cast by the bot,
// enters with a +1/+1 counter: its own entry counters, or a permanent of
// the bot's that declares counters for each creature that enters
// (expectedPlusOneCounters).
func (st *state) entersWithPlusOneCounter(c *protocol.CardView) bool {
	return st.expectedPlusOneCounters([]*protocol.CardView{c}) > 0
}

// countedDrawSelf is the card a creature's own counted draw adds for
// the creature itself: Armorcraft Judge counts itself when it enters
// with a +1/+1 counter (its enters trigger resolves with the Judge on
// the battlefield).
func (p *Policy) countedDrawSelf(st *state, ps purposeSet, self *protocol.CardView) float64 {
	if !p.cfg.PlanCountedDrawsLast || self == nil || !isCreature(self) || isLand(self) ||
		ps.drawsCounted == drawsSubtypeYouControl && !p.cfg.PriceSubtypeCountedDraws {
		return 0
	}
	if st.addsToCountedDraw(ps, self) {
		return 1
	}
	return 0
}
