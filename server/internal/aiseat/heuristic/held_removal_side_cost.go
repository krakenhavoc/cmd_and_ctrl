package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// held_removal_side_cost.go is #10312's Config.HoldRemovalSideCost.
//
// holdCards (holdup.go) reads only plan-eligible casts, and planEligible
// leaves out every cast with a cost that is not mana: life paid at
// announce, a discard, a choice of cost branch. So instant removal with
// such an additional cost made no hold card, and holdUp let the turn's
// line spend its mana. In judged155's seed 15551500 (heads-up, round 4,
// seq 144) dsc-death-toll held Bitter Triumph ({1}{B}, and discard a
// card or pay 3 life) at Qarsi Revenant for +10.25 and cast The Eldest
// Reborn (+3.10) with the mana. The Triumph wasn't castable again before
// its next turn.
//
// A hold card is only its mana: what holdUp keeps open. Life or a card
// is paid when the removal is cast, as it would be now, and its price
// already counts it. So such a cast is a hold card on the removal row
// (holdsRemoval, Config.HoldRemovalMana) when its only costs besides
// mana are life (not a Phyrexian symbol's) and a discard. Every other
// cost (a sacrifice, an exile, counters, energy, an exert, a kicker)
// still keeps it out, as planEligible does.

// sideCostKeys are the cast params a side-cost hold may send: the
// discard and the branch that chooses it or the life.
var sideCostKeys = map[string]bool{"discard_ids": true, "cost_branch": true}

// sideCostHold reports whether m, which planEligible leaves out, is held
// instant removal from hand whose only costs besides mana are life and a
// discard, priced v.
func (p *Policy) sideCostHold(st *state, m legal.Move, v float64) bool {
	if !p.cfg.HoldRemovalSideCost || !p.cfg.HoldRemovalMana || !sideCostOnly(m) || v <= p.cfg.PassThreshold {
		return false
	}
	cp := decode[castParams](m.Params)
	if cp.FromZone != "" && cp.FromZone != "hand" {
		return false
	}
	card := st.castCard(cp)
	if card == nil || !isType(card, "instant") || isPermanentSpell(card) {
		return false
	}
	return p.holdsRemoval(st, m)
}

// sideCostOnly reports whether cast m's costs besides mana are at most
// life (not a Phyrexian symbol's) and a discard.
func sideCostOnly(m legal.Move) bool {
	if m.Kind != legal.KindCast {
		return false
	}
	if c := m.Cost; c != nil {
		if c.PhyrexianLife > 0 || c.Loyalty != 0 || len(c.Counters) > 0 || c.Energy > 0 || c.Exert {
			return false
		}
	}
	for _, k := range nonManaCastKeys {
		if !sideCostKeys[k] && paramsSet(m.Params, []string{k}) {
			return false
		}
	}
	return true
}
