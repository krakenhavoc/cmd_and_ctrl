package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// subtype_drain.go is Config.PriceSubtypeDrains (#8385): a permanent
// whose enters effect drains each opponent by the permanents of a
// subtype its controller controls is priced by the tribe on the
// battlefield.
//
// Malakir Bloodwitch ("each opponent loses life equal to the number of
// Vampires you control. You gain life equal to the life lost this way")
// declared nothing, so its cast was a flat +8.07 beside 0 Vampires or 5
// (bot147's seeds 1470003 T5 and 1470005 T13). It now declares
// SubtypeDrain "Vampire", and the drain is read where Gray Merchant's
// devotion drain is (#6724): xDrainCastValue prices the loss and the life
// it gains, and the kill search counts it. The Bloodwitch counts itself,
// as the trigger resolves with it on the battlefield. In the turn plan
// it goes after the window's other members of the subtype, as Champion
// of Dusk's counted draw does (plan_counted_draw.go). Off, the arena's
// `heuristic-without:PriceSubtypeDrains`, the drain is not seen and the
// cast keeps the price it had before the drain was declared.

// subtypeDrain is the life each opponent loses as card enters under the
// bot's control, by its declared subtype drain: 0 with the config off or
// no such declaration.
func (p *Policy) subtypeDrain(st *state, card *protocol.CardView) int {
	if !p.cfg.PriceSubtypeDrains || card == nil || card.Purpose == nil || card.Purpose.SubtypeDrain == "" {
		return 0
	}
	sub := card.Purpose.SubtypeDrain
	n := 0
	self := false
	if st.view != nil {
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.InstanceID == card.InstanceID {
				self = true
			}
			if c.Controller == st.me && st.subtypeDrawCounts(c, sub) {
				n++
			}
		}
	}
	if !self && hasSubtypeWord(card, strings.ToLower(sub)) {
		n++
	}
	return n
}

// orderSubtypeDrainLast moves candidate c, a subtype drain, after the rest
// of the window when another candidate is of the subtype it counts, and
// reports whether it did.
func (p *Policy) orderSubtypeDrainLast(st *state, c *planCandidate, cands []*planCandidate) bool {
	if !p.cfg.PriceSubtypeDrains || c.card == nil || c.card.Purpose == nil || c.card.Purpose.SubtypeDrain == "" {
		return false
	}
	for _, f := range cands {
		if f != c && f.card != nil && !isLand(f.card) && st.subtypeDrawCounts(f.card, c.card.Purpose.SubtypeDrain) {
			c.class, c.baseClass = planCountedDrawClass, planCountedDrawClass
			return true
		}
	}
	return false
}
