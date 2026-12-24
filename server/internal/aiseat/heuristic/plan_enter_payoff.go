package heuristic

// plan_enter_payoff.go is Config.PlanEnterPayoffsFirst (#7589): in the
// turn plan, a permanent whose triggered row is a declared creature-enter
// payoff (Impact Tremors, Purphoros, Agate Instigator: "whenever another
// creature you control enters") is cast before the creatures and the
// creature tokens it would pay on.
//
// §4's order puts the rest by value, and a cheap payoff is priced below
// the creature beside it. On seed 7740606 (turn 22) the plan was "Goblin
// Rabblemaster → Impact Tremors": the Rabblemaster entered first, and
// the Tremors' 1 damage to each opponent for it was lost. A player casts
// the payoff first.
//
// The payoff is marked enterFirst and keeps its class. In its class it
// goes before the others (planBefore), and it moves up to the earliest
// class of a creature it pays on that adds no mana: a mana creature
// stays first, since the turn's casts may need its mana. A set that
// the new order cannot pay for is tried in §4's order (altOrder), so no
// set the plan could cast before is lost.

// orderEnterPayoffsFirst marks the candidates that are creature-enter
// payoffs, when another candidate is a creature or makes creature
// tokens.
func (p *Policy) orderEnterPayoffsFirst(cands []*planCandidate) {
	if !p.cfg.PlanEnterPayoffsFirst {
		return
	}
	earliest := -1
	for _, c := range cands {
		if len(c.adds) > 0 || enterPayoff(c) {
			continue
		}
		ps := castPurpose(c.card, decode[castParams](c.move.Params))
		if isCreature(c.card) || ps.creatureTokens > 0 {
			if earliest < 0 || c.class < earliest {
				earliest = c.class
			}
		}
	}
	if earliest < 0 {
		return
	}
	for _, c := range cands {
		if !enterPayoff(c) || len(c.adds) > 0 {
			continue
		}
		c.enterFirst = true
		c.class = min(c.class, earliest)
	}
}

// enterPayoff reports whether c casts a permanent with a triggered row
// declared as a creature-enter payoff any creature fires. One that needs a
// creature subtype waits for its own kind, not for every body in the plan.
func enterPayoff(c *planCandidate) bool {
	if c.card == nil || !isPermanentSpell(c.card) || isLand(c.card) {
		return false
	}
	for _, r := range c.card.AbilityRows {
		if r.Kind == "triggered" && untypedEnterPayoff(r.Purpose) != nil {
			return true
		}
	}
	return false
}
