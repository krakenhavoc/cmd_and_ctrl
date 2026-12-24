package game

import "slices"

// replacement_order_skips.go — a CR 616.1 window with one answer that needs
// a look past the declared modifications (replacement_modification.go):
// #7931, an entry window that holds an effect the entering permanent has on
// its OWN entry. A tapland under Kismet enters tapped whichever goes first,
// and Kalonian Hydra under Blind Obedience enters tapped with four counters.
//
// The claim is checked on the board rather than trusted: every state the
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
