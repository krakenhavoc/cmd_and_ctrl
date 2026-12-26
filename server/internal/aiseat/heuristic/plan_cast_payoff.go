package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_cast_payoff.go is Config.PlanCastPayoffsFirst (#7622): in the turn
// plan, a permanent that pays whenever its controller casts a spell goes
// before the spells it pays on.
//
// §4's order casts the draws first and the rest by value, so a payoff
// priced below the spells beside it went last and saw none of them:
// Karn, Jace and then Sunbird's Invocation, whose trigger casts a free
// spell for each of the other two (judged-bd04429d-2070-s2), and
// Faithless Looting before Guttersnipe. A player casts the payoff first.
// plan_enter_payoff.go's rule is the same for creatures that enter.
//
// A payoff is a permanent with a triggered row that declares
// `cast_payoff`, or `fires: you_cast`. When another member that makes no
// mana is a spell it pays on, the payoff moves up to the class before
// that member's: ahead of the draws when it pays on one of them, else
// only ahead of the rest. The mana sources stay first or beside it, and
// baseClass keeps §4's place, so a set the new order can't pay for is
// tried in the old one (altOrder) and no set is lost. A payoff that one
// of the window's sweeps would remove stays after the sweep
// (plan_sweep.go).

// orderCastPayoffsFirst moves each candidate that is a cast payoff ahead
// of the candidates it pays on.
func (p *Policy) orderCastPayoffsFirst(st *state, cands []*planCandidate) {
	if !p.cfg.PlanCastPayoffsFirst {
		return
	}
	for _, c := range cands {
		if len(c.adds) > 0 || c.sweep || !isPermanentSpell(c.card) || isLand(c.card) || st.sweptByCandidate(c, cands) {
			continue
		}
		for _, f := range cands {
			if f == c || len(f.adds) > 0 || !paysOnCast(c.card, f) {
				continue
			}
			c.class = min(c.class, max(f.class-1, 0))
		}
	}
}

// sweptByCandidate reports whether a sweep among cands would remove c's
// permanent if it were already on the battlefield.
func (st *state) sweptByCandidate(c *planCandidate, cands []*planCandidate) bool {
	body := *c.card
	body.Controller = st.me
	for _, s := range cands {
		if !s.sweep || s == c {
			continue
		}
		cp := decode[castParams](s.move.Params)
		sweeps := castPurpose(s.card, cp).sweeps
		for i := range sweeps {
			if st.sweepRemoves(&body, &sweeps[i], st.me, cp.XValue) > 0 {
				return true
			}
		}
	}
	return false
}

// paysOnCast reports whether a triggered row of card pays when the bot
// casts f.
func paysOnCast(card *protocol.CardView, f *planCandidate) bool {
	cp := decode[castParams](f.move.Params)
	for i := range card.AbilityRows {
		r := &card.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil {
			continue
		}
		if r.Purpose.Fires == "you_cast" && castIsOfKind(f.card, r.Purpose.CastSpells) && spellOfFiresSubtype(f.card, r.Purpose.FiresSubtype) {
			return true
		}
		pay := r.Purpose.CastPayoff
		if pay == nil || !castIsOfKind(f.card, pay.Spells) || pay.FromHand && cp.FromZone != "hand" {
			continue
		}
		if manaValue(f.card.ManaCost, cp.XValue) >= pay.MinManaValue {
			return true
		}
	}
	return false
}

// castIsOfKind reports whether casting c casts a spell of the kind a
// cast payoff names: "" is any spell.
func castIsOfKind(c *protocol.CardView, kind string) bool {
	switch kind {
	case "":
		return true
	case "noncreature":
		return !isCreature(c)
	case "instant_or_sorcery":
		return isType(c, "instant") || isType(c, "sorcery")
	case "legendary":
		return isType(c, "legendary")
	}
	return false
}
