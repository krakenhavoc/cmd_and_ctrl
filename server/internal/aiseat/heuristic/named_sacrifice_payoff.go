package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// named_sacrifice_payoff.go is Config.PriceNamedSacrificePayoffs (#7668):
// the "you may sacrifice X. When you do, …" payoffs sacrifice_payoff.go
// had no field for, so their prompts were declined every time (Bolg of
// the North, 22 of 22 in data52's 264 games).
//
//   - Damage: fixed damage (Cornered Crook's 3);
//   - DamageTo: damage, fixed or equal to the sacrificed creature's
//     power, that only a creature (Bolg) or only an opponent or
//     planeswalker (Fireblade Artist) can take;
//   - DestroysCreature: Cavalier of Night;
//   - Counters: +1/+1 counters on the source (Harvester Troll).
//
// The target is chosen after the sacrifice, so each is priced at the best
// opposing one there is now, and at nothing when there is none.

// namedPayoffGain is what those fields of sp are worth for sacrificing
// gone to src's ability.
func (p *Policy) namedPayoffGain(st *state, sp *protocol.SacrificePayoffView, src, gone *protocol.CardView) float64 {
	if !p.cfg.PriceNamedSacrificePayoffs {
		return 0
	}
	var v float64
	switch dmg := sp.Damage; {
	case sp.DamageTo != "":
		if sp.DamageAtPower {
			dmg = gone.Power
		}
		v += p.bestNamedDamage(st, dmg, sp.DamageTo, src)
	case dmg > 0:
		v += p.bestDamageAt(st, dmg, src)
	}
	if sp.DestroysCreature {
		best := 0.0
		for _, c := range st.bfCards() {
			if st.isOpponent(c.Controller) && isCreature(c) && !hasKeyword(c, "indestructible") && !p.payoffCantTarget(c, src) {
				best = max(best, st.cardTargetValue(p.cfg, c.InstanceID))
			}
		}
		v += best
	}
	if sp.Counters > 0 && isCreature(src) && src.InstanceID != gone.InstanceID && !p.neededLand(st, gone) {
		v += float64(sp.Counters*st.counterMultiplier()) * (st.w.Power + st.w.Toughness)
	}
	return v
}

// neededLand reports whether c is a land the deck still wants. Its board
// value is one mana source, less than two +1/+1 counters, but Harvester
// Troll does not trade its fourth land for them.
func (p *Policy) neededLand(st *state, c *protocol.CardView) bool {
	if !isLand(c) || isCreature(c) {
		return false
	}
	_, surplus := p.surplusLandSacrifice(st, c)
	return !surplus
}

// bestNamedDamage is bestDamageAt over the class `to` names only.
func (p *Policy) bestNamedDamage(st *state, dmg int, to string, src *protocol.CardView) float64 {
	if dmg <= 0 {
		return 0
	}
	best := 0.0
	if to == "opponent_or_planeswalker" {
		for _, o := range st.opps {
			if e := st.evals[o.ID]; e != nil && !e.Eliminated {
				best = max(best, p.giftsValue(st, map[string]*giftAmounts{o.ID: {damage: dmg}}, nil))
			}
		}
	}
	for _, c := range st.bfCards() {
		if !st.isOpponent(c.Controller) || p.payoffCantTarget(c, src) {
			continue
		}
		if to == "creature" && !isCreature(c) || to == "opponent_or_planeswalker" && !isType(c, "planeswalker") {
			continue
		}
		if v, ok := p.damageCardValue(st, c.InstanceID, dmg, src); ok {
			best = max(best, v)
		}
	}
	return best
}

// payoffCantTarget reports whether src's ability can't target c, a
// permanent an opponent controls: hexproof, shroud, or protection from
// src (CR 702.11, 702.16, 702.18).
func (p *Policy) payoffCantTarget(c, src *protocol.CardView) bool {
	return p.cfg.PriceNamedSacrificePayoffs &&
		(hasKeyword(c, "hexproof") || hasKeyword(c, "shroud") || protectedFrom(c, src))
}
