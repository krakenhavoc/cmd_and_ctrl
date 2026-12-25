package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// rock_funds_activation.go is Config.RockFundsActivation (#7622): a mana
// rock that pays its way goes before an activation that would strand it.
//
// The turn plan (plan.go) holds only casts, so an activation is weighed
// against each cast on its own, and a mana rock with no open deficit is
// priced below zero on purpose (ADR 0126 §2). In
// judged-dd718204-901-s2 the bot had Sol Ring and one Mountain untapped,
// Arcane Signet in hand and Ransom Note's "{2}, Sacrifice" on offer. It
// activated the Note, and the one mana left could not cast the Signet.
// The Signet off Sol Ring first leaves the Mountain and the Signet's own
// mana, which pay for the Note: both in the same three mana.
// PlanRockFundsSet (#7484) does this for a rock and a second cast.
//
// With the switch on, in the bot's own main phase with an empty stack,
// when the decision is an activation that costs mana, a rock on offer is
// cast first if the mana model pays for the rock and then the
// activation, and does not pay for the activation and then the rock.
// The activation is decided again in the next window. The order stays
// as it was when:
//
//   - the activation has a cost the rock's cast could disturb or the
//     model can't follow: another object as a cost, or a source that
//     itself makes mana (the model would count its mana twice);
//   - an instant or flash card in hand could be paid for after the
//     activation alone and not after both. With
//     Config.RockFundsPastUnpayableInstants (#8066) only such a card
//     counts: in data81's seed 8181300, turn 4, Beast Within ({2}{G})
//     kept Talisman of Dominance back from Skullclamp's equip {1} off
//     two mana, though one mana after the equip could not cast it
//     either, and the Talisman was discarded at cleanup.

// rockFundsActivation returns the rock to cast before the activation d,
// and true, or d and false.
func (p *Policy) rockFundsActivation(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.RockFundsActivation || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) || len(st.generalVals) != len(moves) {
		return d, false
	}
	cost, ok := st.activationManaCost(moves[d.Index])
	if !ok {
		return d, false
	}
	mm := p.manaModel(st)
	base := st.manaAvailable(mm)
	act := &planCandidate{index: d.Index, move: moves[d.Index], cost: cost}
	after := len(base) - cost.total()
	held := st.heldInstantMana(-1)
	if p.cfg.RockFundsPastUnpayableInstants {
		// #8066: an instant the activation alone already leaves
		// unpayable wants none of the mana the rock would take.
		held = st.heldInstantMana(max(after, 0))
	}
	best, bestMana := -1, 0
	for i, m := range moves {
		if !p.isIdleRock(st, m) && !(st.generalVals[i] > p.cfg.PassThreshold && p.rampCastAmount(st, m) > 0 && p.leftoverEligible(st, m)) {
			continue
		}
		cp := decode[castParams](m.Params)
		card := st.castSource(cp.InstanceID)
		rockCost, ok := st.planCastCost(m, card, cp)
		if !ok {
			continue
		}
		rock := &planCandidate{index: i, move: m, card: card, cost: rockCost, adds: castAddsMana(card, castPurpose(card, cp), mm)}
		adds := fundingAdds(rock)
		if adds == 0 {
			continue
		}
		pair := []*planCandidate{rock, act}
		if !planFeasible(base, pair, []int{0, 1}, 3, nil) || planFeasible(base, pair, []int{1, 0}, 3, nil) {
			continue
		}
		if held > 0 && after-rockCost.total()+adds < min(held, after) {
			continue
		}
		if best < 0 || adds > bestMana || (adds == bestMana && st.generalVals[i] > st.generalVals[best]) {
			best, bestMana = i, adds
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("mana source first, it pays for the activation after it; %s", d.Reason)}, true
}

// activationManaCost is the mana m's activation charges, and false when m
// is no activation of a battlefield permanent, costs no mana, pays with
// another object, or its source makes mana.
func (st *state) activationManaCost(m legal.Move) (manaCost, bool) {
	if m.Kind != legal.KindActivate || paramsSet(m.Params, nonManaActivateKeys) || paramsSet(m.Params, []string{"tap_ids"}) {
		return manaCost{}, false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if row == nil || len(src.ManaAbilities) > 0 {
		return manaCost{}, false
	}
	s, x := row.ManaCost, ap.XValue
	if row.ChargedManaCost != nil {
		s = *row.ChargedManaCost
	}
	if m.Cost != nil && m.Cost.Mana != "" {
		s, x = m.Cost.Mana, 0
	}
	c := parseManaCost(s, x)
	return c, c.total() > 0
}
