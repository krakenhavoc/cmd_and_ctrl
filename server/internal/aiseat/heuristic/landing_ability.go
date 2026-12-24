package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// landing_ability.go is Config.PriceLandingAbility (#6715, owner decision
// 2026-12-22): a planeswalker's cast is priced with the best removal it
// can use the turn it lands.
//
// The cast was priced as the walker's body, its kind and its starting
// loyalty (planeswalkerBody). Facing a 25/23 at 9 life, Ugin at 7 loyalty
// (5.80) was cast over Vraska, Betrayal's Sting at 6 (5.40), whose −2
// turns the creature into a Treasure (judged-6a4f9843-2707-s2).
//
// The server lists those abilities with their legal targets
// (CardView.LandingAbilities). Each is worth its best opposing target, as
// a removal spell at it is, less the loyalty it spends, which the body
// already counts.

// landingAbilityValue is what the best removal c could use on landing
// adds to its cast, or zero.
func (p *Policy) landingAbilityValue(st *state, c *protocol.CardView) float64 {
	// #7652 (landing_sacrifice.go): a removal that hangs on a sacrifice.
	best := p.landingSacrificeValue(st, c)
	if !p.cfg.PriceLandingAbility || c == nil {
		return best
	}
	// #7633 (landing_sweep.go): or the sweep it lands with.
	best = max(best, p.landingSweepValue(st, c))
	for i := range c.LandingAbilities {
		a := &c.LandingAbilities[i]
		spent := st.w.Loyalty * float64(max(-a.LoyaltyCost, 0))
		for _, id := range a.Targets {
			t := st.bf[id]
			if t == nil || t.Controller == st.me || !landingRemoves(a, t) {
				continue
			}
			best = max(best, st.cardTargetValue(p.cfg, id)-spent)
		}
	}
	return best
}

// landingRemoves reports whether a takes t off the battlefield.
func landingRemoves(a *protocol.LandingAbilityView, t *protocol.CardView) bool {
	if a.Exiles {
		return true
	}
	if a.Destroys {
		return !hasKeyword(t, "indestructible")
	}
	if isType(t, "planeswalker") && !isCreature(t) {
		return t.Counters["loyalty"] <= a.Damage
	}
	return isCreature(t) && !hasKeyword(t, "indestructible") && t.Toughness-t.DamageMarked <= a.Damage
}
