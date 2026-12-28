package game

// produce_mana_order.go — which CR 614 replacement of a mana production
// applies first (ADR 0040, amendment of 2026-12-28).
//
// CR 616.1 has the affected player choose the order when two or more apply,
// and for a doubler beside Contamination or Damping Sphere the order decides
// how much mana there is. A production can't pause (produce_mana.go), so the
// engine chooses for them, and it's a deliberate shortcut: the order that
// makes the most mana, then the one that keeps the most mana of a colour the
// production asked for, then the order the effects were gathered in.

// maxManaOrderSteps bounds one search. The real window and the planner's
// preview run the same search, so they agree even when it's reached.
const maxManaOrderSteps = 256

// bestManaReplacementLocked is the index in `applicable` of the replacement
// to apply next to the production `ev`: the first step of the best order.
// `skip` reports a replacement that has already applied to this event or
// asks its own question; there must be one it doesn't skip, or the answer
// is -1.
//
// Read-only: it plays the orders out on copies of the event. A production
// replacement rewrites the event and nothing else, the contract
// producedManaPreviewLocked relies on too.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) bestManaReplacementLocked(ev *ReplacementEvent, applicable []activeReplacement, skip func(activeReplacement) bool) int {
	first, open := -1, 0
	for i := range applicable {
		if skip(applicable[i]) {
			continue
		}
		if first < 0 {
			first = i
		}
		open++
	}
	// Multiplying commutes: the order matters only beside a replacement
	// that recolours the mana or makes less of it.
	if open < 2 || !g.manaLoweringReplacementsExistLocked() {
		return first
	}
	steps := maxManaOrderSteps
	applied := map[ReplacementEffectID]bool{}
	var play func(ev ReplacementEvent, applicable []activeReplacement) (int, manaOrderResult)
	play = func(ev ReplacementEvent, applicable []activeReplacement) (int, manaOrderResult) {
		best, bestResult := -1, manaOrderResult{}
		for i, a := range applicable {
			if applied[a.id] || skip(a) {
				continue
			}
			if best >= 0 && steps <= 0 {
				break
			}
			steps--
			next := ev
			next.ManaColors = append([]string(nil), ev.ManaColors...)
			if a.effect.Replace != nil {
				_ = a.effect.Replace(&next, g, a.source)
			}
			applied[a.id] = true
			var r manaOrderResult
			if !next.Canceled {
				_, r = play(next, g.gatherActiveReplacementsReadOnlyLocked(&next))
			}
			delete(applied, a.id)
			if best < 0 || r.betterThan(bestResult) {
				best, bestResult = i, r
			}
		}
		if best < 0 {
			return -1, manaOrderResultOf(ev.ManaColors, ev.manaAsked)
		}
		return best, bestResult
	}
	scratch := *ev
	// An event with no ID reads no once-per-event record: `applied` and
	// `skip` stand in for it (producedManaPreviewLocked).
	scratch.ID = 0
	best, _ := play(scratch, applicable)
	return best
}

// manaOrderResult is what one order of replacements makes.
type manaOrderResult struct {
	// total is how much mana, and asked how much of it is of a colour the
	// production asked for, or could be (a colour of the player's choice).
	total, asked int
}

func (r manaOrderResult) betterThan(o manaOrderResult) bool {
	if r.total != o.total {
		return r.total > o.total
	}
	return r.asked > o.asked
}

func manaOrderResultOf(made, asked []string) manaOrderResult {
	r := manaOrderResult{total: len(made)}
	for _, c := range made {
		if c == ManaOfChosenColor || containsColor(asked, c) {
			r.asked++
		}
	}
	return r
}
