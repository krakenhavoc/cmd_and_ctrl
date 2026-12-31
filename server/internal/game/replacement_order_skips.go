package game

import "slices"

// replacement_order_skips.go — two CR 616.1 windows with one answer that
// need a look past the declared modifications (replacement_modification.go):
//
//   - #7931: an entry window that holds an effect the entering permanent has
//     on its OWN entry. A tapland under Kismet enters tapped whichever goes
//     first, and Kalonian Hydra under Blind Obedience enters tapped with
//     four counters.
//   - #7932: a damage window that holds one "prevent all of that damage"
//     shield (Nine Lives) beside effects that only change the amount. It is
//     all prevented in every order.
//
// Both check the claim on the board rather than trust it: every state the
// other effects could leave the event in is gathered again, and a window in
// which an effect drops out, or a new one joins, is asked as before.

// changesEntryPlainly reports whether a gathered effect is one declared
// change to an entry that commutes with the others: a permanent's
// (interchangeable), or one the entering permanent has on its own entry
// (#7931). Unleash counts with its "may" set aside: a counter it adds, or
// doesn't, commutes too, and commutingEntryOrder leaves its question to be
// asked by itself.
func (a activeReplacement) changesEntryPlainly() bool {
	if isOwnEntryReplacementID(a.id) {
		a.id = 0
	}
	if a.effect.entryKeyword == KeywordUnleash {
		a.effect.Optional, a.effect.SelfReplacement = false, false
	}
	return a.effect.Modification.commutesOnEntry() && a.interchangeable()
}

// commutingEntryOrder is the order commuting entry effects are applied in:
// the ones that ask nothing first, so a "may" (unleash) is left alone in
// the window and asks its own question.
func commutingEntryOrder(applicable []activeReplacement) []activeReplacement {
	out := slices.Clone(applicable)
	slices.SortStableFunc(out, func(a, b activeReplacement) int {
		switch x, y := asksItsOwnQuestion(a.effect), asksItsOwnQuestion(b.effect); {
		case x == y:
			return 0
		case x:
			return 1
		}
		return -1
	})
	return out
}

// ownEntryWindowMovesLocked reports whether an entry window that holds one
// of the entering permanent's own effects changes as its effects are
// applied: with some of them applied, another is no longer there or a new
// one is (Gond Gate's "if it would enter tapped, it enters untapped
// instead", which Kismet switches on). Then the order may matter. It also
// answers true when every effect asks a question, which leaves nothing to
// apply first. A window with no own effect is false: the per-order check in
// commutingEntryModificationsLocked is its whole test (#7745).
//
// The declared changes commute, so what is left of the entry depends on
// WHICH have been applied and not on their order: every proper subset is
// tried, at most 2^6.
//
// Caller must hold g.mu (write).
func (g *Game) ownEntryWindowMovesLocked(ev *ReplacementEvent, applicable []activeReplacement) bool {
	own, silent := false, false
	for _, a := range applicable {
		if !a.changesEntryPlainly() {
			return false // not a commuting window at all
		}
		own = own || isOwnEntryReplacementID(a.id)
		silent = silent || !asksItsOwnQuestion(a.effect)
	}
	if !own {
		return false
	}
	if !silent {
		return true
	}
	for applied := 1; applied < 1<<len(applicable)-1; applied++ {
		probe := ev.modificationProbe()
		var left []activeReplacement
		for i, a := range applicable {
			if applied&(1<<i) != 0 {
				a.effect.Modification.Apply(probe)
			} else {
				left = append(left, a)
			}
		}
		if !g.windowStillHoldsLocked(probe, applicable, left) {
			return true
		}
	}
	return false
}

// windowStillHoldsLocked gathers the replacements for a changed copy of the
// event, and reports whether every one of `want` still applies and nothing
// outside `window` does.
//
// Caller must hold g.mu (write).
func (g *Game) windowStillHoldsLocked(probe *ReplacementEvent, window, want []activeReplacement) bool {
	now := g.gatherActiveReplacementsLocked(probe)
	holds := func(list []activeReplacement, id ReplacementEffectID) bool {
		return slices.ContainsFunc(list, func(a activeReplacement) bool { return a.id == id })
	}
	for _, a := range now {
		if !holds(window, a.id) {
			return false
		}
	}
	for _, a := range want {
		if !holds(now, a.id) {
			return false
		}
	}
	return true
}

// preventsAllPlainly reports whether a gathered effect is a mandatory
// "prevent all of that damage" shield whose additional effect, if any, is
// the same however much it prevented (ReplacementEffect.PreventsAll).
func (a activeReplacement) preventsAllPlainly() bool {
	e := a.effect
	return e.PreventsAll && e.Prevention && !asksItsOwnQuestion(e) && !e.SelfReplacement &&
		!e.RedirectsDamage && !e.ActsOnItsSource && !e.ThenInstead &&
		e.BudgetCounters == "" && e.BudgetPerTurn == 0
}

// preventsPartlyPlainly reports whether a gathered effect is a mandatory
// partial prevention that is nothing more than the reduction it declares:
// Gisela's "prevent half that damage, rounded up", or a static "prevent 1
// of that damage" (#10376). It has no additional effect, no budget and no
// charge (CR 615.7), and redirects nothing.
func (a activeReplacement) preventsPartlyPlainly() bool {
	e := a.effect
	switch e.Modification.op {
	case modificationHalve, modificationPrevent:
	default:
		return false
	}
	if a.id >= selfReplacementIDBase && a.id < scopedReplacementIDBase {
		return false
	}
	return e.Prevention && !e.PreventsAll && !asksItsOwnQuestion(e) && !e.SelfReplacement &&
		e.EntryController == nil && !e.RedirectsDamage && !e.ActsOnItsSource && !e.Preemptive &&
		!e.ThenInstead && e.Then.Key() == "" && e.BudgetCounters == "" && e.BudgetPerTurn == 0
}

// preventAllShieldLocked is the shield that settles a damage window (#7932),
// or nil when the order is a question: exactly one effect prevents all of
// the damage (Nine Lives, Take the Bait), and each of the others is a
// declared change of the amount and nothing else (Furnace of Rath, Torbran).
// The damage is all prevented in every order, once, by that shield, so it is
// applied first and the rest have nothing left to change.
//
// A shield with no additional effect at all (Take the Bait, Fog) also
// settles a window beside partial preventions that have none of their own
// (#10376, the owner's call): Gisela's halving. Every order prevents all of
// the damage (CR 616.1e, 616.1f), and since neither effect does anything
// more, the order only says which of them gets the credit, which nothing
// reads. A partial prevention that takes the damage to 0 has prevented it
// all, so that order is the same too.
//
// What still asks:
//
//   - a partial prevention beside a shield with an additional effect.
//     Gisela's "prevent half, rounded up" takes all of 1 damage, and then
//     Nine Lives gets no counter.
//   - a partial prevention with an additional effect, a budget or a charge
//     ("prevent the next 3", CR 615.7), and two shields that prevent all,
//     which differ in whose additional effect runs.
//   - a redirection, or any undeclared effect.
//   - an amount that takes the event out of the shield's reach, or brings
//     another effect in. Every order the others could be applied in before
//     the shield is played on a copy of the event and gathered again.
//   - a trigger on the battlefield that reads how much was prevented (CR
//     615.13; Selfless Squire), for which doubling first is worth more, and
//     for which it matters which prevention prevented it.
//
// Caller must hold g.mu (write).
func (g *Game) preventAllShieldLocked(ev *ReplacementEvent, applicable []activeReplacement) []activeReplacement {
	if ev == nil || ev.Kind != RepEventDamage || len(applicable) < 2 || len(applicable) > maxCommutingEntryEffects {
		return nil
	}
	var shield, changers []activeReplacement
	partial := false
	for _, a := range applicable {
		switch {
		case a.preventsAllPlainly():
			shield = append(shield, a)
		case a.effect.Modification.changesAmount() && a.interchangeable():
			changers = append(changers, a)
		case a.preventsPartlyPlainly():
			changers, partial = append(changers, a), true
		default:
			return nil
		}
	}
	if len(shield) != 1 || g.battlefieldWatchesLocked(EventDamagePrevented) {
		return nil
	}
	if partial && shield[0].effect.Then.Key() != "" {
		return nil // #10376: Gisela can take all of 1 damage from Nine Lives
	}
	var walk func(left *ReplacementEvent, rest []activeReplacement) bool
	walk = func(left *ReplacementEvent, rest []activeReplacement) bool {
		for i, a := range rest {
			probe := left.modificationProbe()
			if !a.effect.Modification.Apply(probe) {
				return false
			}
			if a.effect.Prevention && probe.DamageAmount <= 0 {
				continue // it prevented all of it, and nobody reads which did (#10376)
			}
			if !g.windowStillHoldsLocked(probe, applicable, shield) {
				return false
			}
			if !walk(probe, slices.Delete(slices.Clone(rest), i, i+1)) {
				return false
			}
		}
		return true
	}
	if !walk(ev, changers) {
		return nil
	}
	return shield
}
