package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hold_specials.go is #7115's Config.HoldUpChargesSpecials: a CR 116.2
// special action's mana counts against a held answer's.
//
// holdUp (holdup.go) weighs the mana a line of casts and activations
// spends against an instant held for the opponents' turns, and
// takeSpendsHeld (held_spend.go) does the same at instant speed. Neither
// read a special action, whose move carries no stamped cost: with Pongify
// held at +6.52 the bot foretold Lifestream's Blessing for +1.00 with its
// only blue source (54402 B, T8), and turned Arixmethes face up under it
// a turn later. With the switch on, both read the cost the card's
// special-action row charges.

// specialActionCost is the mana special action m charges: its row's
// charged cost, or the printed one when the view has not priced it, with
// the announced X. ok is false for an action whose row cannot be found.
func (st *state) specialActionCost(m legal.Move) (manaCost, bool) {
	sp := decode[specialActionParams](m.Params)
	card := st.bf[sp.CardID]
	if card == nil {
		card = st.castSource(sp.CardID)
	}
	if card == nil {
		card = st.companionCard(sp.CardID)
	}
	row := specialActionRow(card, sp)
	if row == nil {
		return manaCost{}, false
	}
	cost := row.Cost
	if row.ChargedCost != nil {
		cost = *row.ChargedCost
	}
	return parseManaCost(cost, sp.XValue), true
}

// specialActionRow is the row of c that params sp take, or nil.
func specialActionRow(c *protocol.CardView, sp specialActionParams) *protocol.SpecialActionView {
	if c == nil {
		return nil
	}
	for i := range c.SpecialActions {
		r := &c.SpecialActions[i]
		if r.Kind != sp.Kind || r.Door != sp.Door {
			continue
		}
		if sp.Route != "" && r.Route != sp.Route {
			continue
		}
		return r
	}
	return nil
}

// chargedSpecial is specialActionCost under the switch, for an action
// that costs mana.
func (p *Policy) chargedSpecial(st *state, m legal.Move) (manaCost, bool) {
	if !p.cfg.HoldUpChargesSpecials || m.Kind != legal.KindSpecialAction {
		return manaCost{}, false
	}
	if !p.cfg.CompanionWaits && decode[specialActionParams](m.Params).Kind == "companion" {
		// #6768 (companion_waits.go): the {3} read as unknown.
		return manaCost{}, false
	}
	c, ok := st.specialActionCost(m)
	if !ok || c.total() == 0 {
		return manaCost{}, false
	}
	return c, true
}
