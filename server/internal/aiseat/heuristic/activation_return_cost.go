package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// activation_return_cost.go is #8069's Config.ActivationReturnsTokenCost.
//
// A cast's return-a-permanent additional cost is charged selfReturnCost
// (moves.go, #5247), but an activated ability's "Return a land you control
// to its owner's hand" (activateParams.ReturnIDs, #1213) was charged
// nothing, so every "(returning X)" variant of one activation tied and the
// enumerator's first one was taken. In #3615 judged71 (seed 7171204, round
// 6) that was Wonderscape Sage returning the Forest Dryad token Jyoti had
// just made, for the same draw a tapped Island gives.
//
// A token put into a hand ceases to exist (CR 111.7), so it costs its
// whole permanentValue, as selfReturnCost charges it. A returned card is
// left free: whether a land back in hand costs anything turns on the land
// drops left and what the row does with it, which the row's own price
// already weighs. Ninjutsu prices its returned attacker itself
// (ninjutsu.go) and never reaches this.
//
// #8369's Config.ReturnReadsNonbasicDiscard reads the one row whose
// effect turns on the land returned: Wonderscape Sage's "{T}, Return a
// land you control to its owner's hand: Draw a card. Then discard a card
// unless that land had a nonbasic land type." (DiscardsUnlessNonbasic,
// #8057). In judged83 (seed 8383207, round 6) all twelve returns were
// priced +0.60 and the bot returned a basic Forest and discarded an
// Island, with a tapped Urza's Tower and Power Plant on the board that
// draw without the discard. With the switch on, a returned land whose type
// line shows no nonbasic land type (CR 205.3i) is charged the hand's
// likely discard (likelyDiscard's discardKeepPrice) per card the row
// declares, and an untapped land returnedUntappedCost, since the tapped
// one has given its mana this turn. An Omo land with an everything
// counter shows every land type, so it draws without the discard.
//
// The discard comes after the draw, so the hand's lowest card now stands
// in for the lowest card then.

// returnedUntappedCost is what returning an untapped land costs over a
// tapped one at the same row: a tie-break.
const returnedUntappedCost = 0.05

// hasNonbasicLandType reports whether land l's type line names a land
// type other than the five basic ones.
func hasNonbasicLandType(l *protocol.CardView) bool {
	for t := range nonbasicLandTypes {
		if hasSubtype(l.TypeLine, t) {
			return true
		}
	}
	return false
}

// activationReturnCost is what returning ids to pay an activated
// ability's cost gives up: each token's whole value. Zero when the
// Config does not price it.
//
// With ReturnReadsNonbasicDiscard and a row (may be nil) that declares
// DiscardsUnlessNonbasic, a returned land with no nonbasic land type is
// charged the likely discard too, and an untapped one
// returnedUntappedCost.
func (p *Policy) activationReturnCost(st *state, row *protocol.ActivatedAbilityView, ids []string) float64 {
	var v float64
	for _, id := range ids {
		c := st.bf[id]
		if c == nil {
			continue
		}
		if p.cfg.ActivationReturnsTokenCost && c.IsToken {
			v += st.selfReturnCost(c)
		}
		v += p.nonbasicDiscardCost(st, row, c)
	}
	return v
}

// nonbasicDiscardCost is ReturnReadsNonbasicDiscard's charge for
// returning land c to pay row.
func (p *Policy) nonbasicDiscardCost(st *state, row *protocol.ActivatedAbilityView, c *protocol.CardView) float64 {
	if !p.cfg.ReturnReadsNonbasicDiscard || row == nil || row.Purpose == nil || row.Purpose.DiscardsUnlessNonbasic <= 0 || !isLand(c) {
		return 0
	}
	var v float64
	if !c.Tapped {
		v += returnedUntappedCost
	}
	if hasNonbasicLandType(c) {
		return v
	}
	if d := st.likelyDiscard(p.cfg); d != nil {
		v += float64(row.Purpose.DiscardsUnlessNonbasic) * max(st.discardKeepPrice(p.cfg, d.InstanceID), 0)
	}
	return v
}
