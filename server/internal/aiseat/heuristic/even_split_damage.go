package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// #7960: Fireball's "X damage divided evenly, rounded down, among any
// number of targets" declared nothing, so each target it named was priced
// as an undeclared pick (removal at a permanent, harm at a player)
// whatever share of X it got. The enumerator offers every split, and the
// bot took the widest: X=2 at seven targets, 0 damage each, at +24.41
// over a lethal X=8 at one creature (bot69's audit, seed 6969105 T8).
//
// The entry now declares DamageIsX with DamageDividedEvenly. Under
// Config.PriceEvenSplitDamage each pick takes X divided by the number of
// picks for that clause, rounded down, and is priced as declared damage
// (by whether it kills); a split whose share is 0 deals nothing, so the
// cast is declined (evenSplitDealsNothing). Off
// (`heuristic-without:PriceEvenSplitDamage`), the entry is hidden and
// the picks are priced as undeclared ones, as before.

// entryAtEvenSplit is a target entry with an even split resolved, for a
// move that names n picks for its clause: entryAtX has already made its
// Damage the X, and each pick takes Damage/n. With on false such an
// entry is nil, today's undeclared pick. Every other entry is returned as
// it is. A copy, so the card's own view is untouched.
func entryAtEvenSplit(e *protocol.TargetPurposeView, n int, on bool) *protocol.TargetPurposeView {
	if e == nil || !e.DamageDividedEvenly {
		return e
	}
	if !on {
		return nil
	}
	out := *e
	out.Damage = 0
	if n > 0 && e.Damage > 0 {
		out.Damage = e.Damage / n
	}
	out.DamageDividedEvenly = false
	return &out
}

// picksFor is how many of targets answer t's clause (its slot in its
// mode's statement).
func picksFor(targets []targetRef, t targetRef) int {
	n := 0
	for _, u := range targets {
		if u.Slot == t.Slot && u.Mode == t.Mode {
			n++
		}
	}
	return n
}

// evenSplitDealsNothing reports whether a cast's evenly divided X gives
// each of its picks nothing (more picks than X, as Fireball's ruling
// says), or it names no pick at all: then the spell does nothing for its
// mana. bot69's head to head had a zero-target Fireball at X=2 cast at
// the flat +0.60.
func (p *Policy) evenSplitDealsNothing(card *protocol.CardView, cp castParams, targets []targetRef) bool {
	if !p.cfg.PriceEvenSplitDamage {
		return false
	}
	if len(targets) == 0 {
		e := castEntryFor(card, cp, targetRef{})
		return e != nil && e.DamageDividedEvenly
	}
	for _, t := range targets {
		if e := castEntryFor(card, cp, t); e != nil && e.DamageDividedEvenly {
			return max(cp.XValue, 0)/picksFor(targets, t) == 0
		}
	}
	return false
}
