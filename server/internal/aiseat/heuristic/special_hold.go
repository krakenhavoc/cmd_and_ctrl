package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// special_hold.go is #7115's Config.HoldUpSpecialActions: a special
// action (foretell, turn face up, suspend, plot) spends the mana a held
// card keeps open like any cast does.
//
// holdUp (holdup.go) weighed only a cast or an activation against the
// instant it holds, and takeSpendsHeld (held_spend.go) read the cost of
// those two kinds only. A special action's move carries no stamped cost
// and is priced at a flat SpecialActionValue (1.00), so it went through
// whatever the hold was worth: on #3615's precon tables (54402 B, round
// data22) dsc-jump-scare passed with "hold for an opponent's turn:
// Pongify → Demon of Fate's Design (+6.52)", then foretold Lifestream's
// Blessing with the same two lands, and took 6 from the Demon it held
// Pongify for. The next turn it turned Arixmethes face up the same way.
//
// With the switch on, a special action is charged the mana its card's
// special_actions row says the engine charges (ChargedCost, or the
// printed Cost when no modifier reaches it). holdUp then weighs the
// action like an activation in the line, and at instant speed
// takeSpendsHeld makes it wait while the held removal is worth more. An
// action whose row cannot be found keeps the old behaviour.

// specialActionCost is the mana special action move m costs, read off
// its card's special_actions row. ok is false when the switch is off, m
// is no special action, or no row matches.
func (p *Policy) specialActionCost(st *state, m legal.Move) (manaCost, bool) {
	if !p.cfg.HoldUpSpecialActions || m.Kind != legal.KindSpecialAction {
		return manaCost{}, false
	}
	sp := decode[specialActionParams](m.Params)
	if sp.CardID == "" {
		return manaCost{}, false
	}
	card := st.castSource(sp.CardID)
	if card == nil {
		card = st.bf[sp.CardID]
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

// specialActionRow is card's special_actions row for the action sp
// names: the same kind, and the same route, door and printed cost when
// the move names them.
func specialActionRow(card *protocol.CardView, sp specialActionParams) *protocol.SpecialActionView {
	if card == nil {
		return nil
	}
	for i := range card.SpecialActions {
		r := &card.SpecialActions[i]
		if r.Kind != sp.Kind || (sp.Route != "" && r.Route != sp.Route) || (sp.Door != "" && r.Door != sp.Door) || (sp.Cost != "" && r.Cost != sp.Cost) {
			continue
		}
		return r
	}
	return nil
}
