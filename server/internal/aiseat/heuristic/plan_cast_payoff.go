package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_cast_payoff.go is Config.PlanCastPayoffsFirst (#7654): in the turn
// plan, a permanent that pays whenever its controller casts a spell goes
// down before the spells it pays on.
//
// §4's order casts the draws before the rest, so a plan of Guttersnipe
// ("whenever you cast an instant or sorcery spell, 2 damage to each
// opponent") and Faithless Looting cast the Looting first, and the
// Guttersnipe missed it (judged-0cb874c7-1535-s2: 4 damage to each
// opponent, with Veyran doubling the trigger). Both orders cast the same
// two cards for the same mana, so a player casts the payoff first.
//
// The payoff is read from its triggered row's declared cast_payoff. The
// set the search chose and its value do not change, only which member is
// cast first. Members that make mana keep their place before the payoff,
// and held members (§5) theirs after everything. A plan with a sweep
// keeps §4's order, since the sweep may take the payoff with it, and so
// does one with a spell that untaps lands, whose payment is its own
// (plan_land_refunds.go).
//
// The new order must pay for every member. The plan's walk assumes the
// worst where the auto-tapper's order ties, and here it paid Guttersnipe
// with the Mountain and Volcanic Island and left Exotic Orchard, which
// made no red. The bot shapes that payment (KeepManaSources locks the
// next spell's colours, keep_mana.go), so an order the worst case refuses
// is tried once more with the later members' coloured symbols set aside
// first, as HoldKeepsColours does (hold_keeps_colours.go).

// castPayoffFirst is pl with its cast payoff moved before the members
// that set it off, when that order can be paid for.
func (p *Policy) castPayoffFirst(st *state, pl turnPlan) turnPlan {
	if !p.cfg.PlanCastPayoffsFirst {
		return pl
	}
	var mana, rest, held []*planCandidate
	for _, c := range pl.members {
		switch {
		case c.sweep || c.refund != nil:
			return pl
		case pl.isHeld(c):
			held = append(held, c)
		case len(c.adds) > 0:
			mana = append(mana, c)
		default:
			rest = append(rest, c)
		}
	}
	pay := -1
	for i, c := range rest {
		if i > 0 && !c.card.Unimplemented && isPermanentSpell(c.card) && paysOnAnyCast(c.card, rest[:i]) {
			pay = i
			break
		}
	}
	if pay < 0 {
		return pl
	}
	order := append(append([]*planCandidate{}, mana...), rest[pay])
	order = append(order, rest[:pay]...)
	order = append(order, rest[pay+1:]...)
	order = append(order, held...)
	if !payableInOrder(st.manaAvailable(p.manaModel(st)), order, len(mana), p.cfg.KeepManaSources) {
		return pl
	}
	pl.members = order
	return pl
}

// payableInOrder reports whether members can be paid in order from base,
// either as planWalk pays them or, with keeps, with the coloured symbols of the ones
// after members[first] set aside before members[first] is paid.
func payableInOrder(base []manaUnit, members []*planCandidate, first int, keeps bool) bool {
	if planFeasible(base, members, identityOrder(len(members)), 1<<len(members)-1, nil) {
		return true
	}
	if !keeps {
		return false
	}
	units := append([]manaUnit(nil), base...)
	var ok bool
	for i, c := range members {
		cost := c.cost
		if i == first {
			for _, l := range members[i+1:] {
				if units, ok = payMana(units, manaCost{colored: l.cost.colored, admits: l.cost.admits}, nil); !ok {
					return false
				}
			}
		} else if i > first {
			cost = manaCost{generic: c.cost.generic, admits: c.cost.admits}
		}
		if units, ok = payMana(units, cost, nil); !ok {
			return false
		}
		for _, a := range c.adds {
			units = addSource(units, a, nil)
		}
	}
	return true
}

// paysOnAnyCast reports whether casting one of spells sets off a declared
// cast payoff of card c's.
func paysOnAnyCast(c *protocol.CardView, spells []*planCandidate) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.CastPayoff == nil {
			continue
		}
		for _, f := range spells {
			if castPays(*r.Purpose.CastPayoff, &killPiece{
				mv:       manaValue(f.card.ManaCost, decode[castParams](f.move.Params).XValue),
				creature: isCreature(f.card),
				instSorc: isType(f.card, "instant") || isType(f.card, "sorcery"),
			}) {
				return true
			}
		}
	}
	return false
}
