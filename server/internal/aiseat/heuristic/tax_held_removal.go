package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tax_held_removal.go is Config.TaxKeepsRemoval (#7617): on its own turn the
// bot does not pay an opponent's card tax with the mana its instant removal
// needs on the opponents' turns.
//
// tax.go weighs a tax against the turn plan's next cast, and held_spend.go
// against a held card on an opponent's turn. On the bot's own turn, with its
// last spell cast and nothing planned after it, nothing weighed the tax: at
// 10 life facing Goldspan Dragon, Krenko and Purphoros, the bot paid {1} for
// Rhystic Study with its last two untapped lands and Terminate in hand, and
// could not cast it (judged-85176141-1155-s1).
//
// Removal is held for the opponents' turns (hold_removal.go), so its mana is
// spoken for. For each instant in hand that the bot can cast now and cannot
// after the tax, its best removal of an opposing creature is priced as a cast
// (valueOf) at holdRemovalShare, the share holdUp gives held removal, and the
// bot declines when that is more than the tax's gift to its owner.

// taxAgainstRemoval answers an opponent's mana tax on the bot's own turn when
// paying it would leave instant removal uncastable. ok is false when it has
// nothing to say.
func (p *Policy) taxAgainstRemoval(st *state, ch *protocol.PendingChoiceView) (decline bool, why string, ok bool) {
	if !p.cfg.TaxKeepsRemoval || !p.cfg.HoldInstantRemoval || !st.myTurn || beforeMainStep(st.step) || st.seat == nil ||
		ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me ||
		ch.PayCost == "" || ch.PayCards != nil || len(ch.PayEither) > 0 || ch.PayEnergy != nil || ch.PayLife != nil ||
		ch.PayDamage != nil || ch.PayNothing || ch.TapCost != nil || ch.PhyrexianSymbols > 0 || ch.AnyPlayerOffer != nil {
		return false, "", false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller == st.me || src.Controller == "" || st.targetedByMe(src.InstanceID) {
		return false, "", false
	}
	gift, found := declineGift(src)
	if !found {
		return false, "", false
	}
	cost := -p.giftsValue(st, map[string]*giftAmounts{src.Controller: &gift}, nil)
	tax := parseManaCost(ch.PayCost, 0)
	base := st.manaAvailable(p.manaModel(st))
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		v, mana, ok := p.heldRemovalPrice(st, c)
		if !ok || !costLeavesHeld(base, tax, mana) {
			continue
		}
		if keep := holdRemovalShare * v; keep > cost {
			return true, fmt.Sprintf("tax: keep the mana for %s on their turns (+%.2f) over the tax's gift (−%.2f)", c.Name, keep, cost), true
		}
	}
	return false, "", false
}

// heldRemovalPrice is the price and mana cost of c's best cast at one
// opposing creature it removes. ok is false when c is not one-target instant
// removal, or has no such target now.
func (p *Policy) heldRemovalPrice(st *state, c *protocol.CardView) (float64, manaCost, bool) {
	lt := c.LegalTargets
	if !isType(c, "instant") || lt == nil || lt.Max != 1 || c.Modes != nil || len(c.Clauses) > 0 ||
		c.AdditionalCost != nil || c.AlternativeCostRequired {
		return 0, manaCost{}, false
	}
	best, mana, found := 0.0, manaCost{}, false
	for i := range st.view.Battlefield.Cards {
		bc := &st.view.Battlefield.Cards[i]
		if bc.Controller == st.me || !isCreature(bc) || !slices.Contains(lt.Cards, bc.InstanceID) {
			continue
		}
		t := targetRef{Kind: "card", ID: bc.InstanceID}
		cp := castParams{InstanceID: c.InstanceID, FromZone: "hand", Targets: []targetRef{t}}
		if !removalPick(c, cp, t) {
			continue
		}
		m, ok := castMoveOf(c, cp)
		if !ok {
			continue
		}
		cost, ok := st.planCastCost(m, c, cp)
		if !ok {
			continue
		}
		if v, _ := p.valueOf(st, m); v > best {
			best, mana, found = v, cost, true
		}
	}
	return best, mana, found
}
