package heuristic

// plan_payoff_payment.go is the payment half of Config.PlanCastPayoffsFirst
// (#7654). plan_cast_payoff.go orders a cast payoff before the spells it
// pays on, and a set that order can't pay for falls back to §4's.
//
// The plan's walk assumes the worst where the auto-tapper's order ties. In
// judged-0cb874c7-1535-s2 it paid Guttersnipe with the Mountain and
// Volcanic Island and left Exotic Orchard, which made no red, so Faithless
// Looting went first and set off nothing. The bot shapes that payment
// (KeepManaSources locks the next spell's colours, keep_mana.go), so an
// order the worst case refuses is tried once more here with the later
// members' coloured symbols set aside first, as HoldKeepsColours does
// (hold_keeps_colours.go).
//
// The set the search chose and its value do not change, only which member
// is cast first. Members that make mana stay before the payoff and held
// members (§5) after everything. A plan with a sweep keeps its order, and
// so does one with a spell that untaps lands, whose payment is its own
// (plan_land_refunds.go).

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
		if i > 0 && !c.card.Unimplemented && isPermanentSpell(c.card) && paysOnAny(c, rest[:i]) {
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

// paysOnAny reports whether a triggered row of c pays on casting one of spells.
func paysOnAny(c *planCandidate, spells []*planCandidate) bool {
	for _, f := range spells {
		if paysOnCast(c.card, f) {
			return true
		}
	}
	return false
}
